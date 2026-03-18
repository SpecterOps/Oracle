package agent

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	pb "github.com/labkit/labkit/gen/labkit/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server implements the AgentService gRPC server.
type Server struct {
	pb.UnimplementedAgentServiceServer
	sm      *StateMachine
	storage *Storage

	mu       sync.Mutex
	executor Executor
}

func NewServer(storage *Storage) *Server {
	return &Server{
		sm:      NewStateMachine(),
		storage: storage,
	}
}

func (s *Server) Upload(stream grpc.ClientStreamingServer[pb.UploadRequest, pb.UploadResponse]) error {
	// Validate state transition upfront before consuming any stream messages.
	if err := s.sm.CanTransition(ActionUpload); err != nil {
		return status.Errorf(codes.FailedPrecondition, "cannot upload: %v", err)
	}

	first, err := stream.Recv()
	if err != nil {
		return status.Errorf(codes.InvalidArgument, "failed to receive metadata: %v", err)
	}

	meta := first.GetMetadata()
	if meta == nil {
		return status.Error(codes.InvalidArgument, "first message must contain metadata")
	}

	filename := meta.GetFilename()
	if filename == "" {
		return status.Error(codes.InvalidArgument, "filename is required")
	}

	if _, err := s.sm.Transition(ActionUpload); err != nil {
		return status.Errorf(codes.FailedPrecondition, "cannot upload: %v", err)
	}

	hasher := sha256.New()
	var data []byte

	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return status.Errorf(codes.Internal, "receive chunk: %v", err)
		}

		chunk := msg.GetChunk()
		if chunk == nil {
			return status.Error(codes.InvalidArgument, "expected chunk data")
		}

		data = append(data, chunk...)
		hasher.Write(chunk)
	}

	if prev := s.sm.BinaryPath(); prev != "" {
		_ = s.storage.Remove(prev)
	}

	path, err := s.storage.Store(filename, data)
	if err != nil {
		return status.Errorf(codes.Internal, "store binary: %v", err)
	}

	s.sm.SetBinaryPath(path)
	s.sm.SetProcessInfo(nil)

	return stream.SendAndClose(&pb.UploadResponse{
		Sha256:        fmt.Sprintf("%x", hasher.Sum(nil)),
		BytesReceived: int64(len(data)),
	})
}

func (s *Server) Execute(_ context.Context, req *pb.ExecuteRequest) (*pb.ExecuteResponse, error) {
	binaryPath := s.sm.BinaryPath()
	if binaryPath == "" {
		return nil, status.Error(codes.FailedPrecondition, "no binary uploaded")
	}

	if _, err := s.sm.Transition(ActionExecute); err != nil {
		return nil, status.Errorf(codes.FailedPrecondition, "cannot execute: %v", err)
	}

	exec := NewExecutor(s.storage.TempDir())
	s.mu.Lock()
	s.executor = exec
	s.mu.Unlock()

	var timeout time.Duration
	if req.GetTimeoutSeconds() > 0 {
		timeout = time.Duration(req.GetTimeoutSeconds()) * time.Second
	}

	var env []string
	for k, v := range req.GetEnv() {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	pid, err := exec.Start(binaryPath, req.GetArgs(), env, timeout)
	if err != nil {
		_, _ = s.sm.Transition(ActionFail)
		s.sm.SetProcessInfo(&pb.ProcessInfo{
			ErrorMessage: err.Error(),
		})
		return nil, status.Errorf(codes.Internal, "start process: %v", err)
	}

	// Background goroutine to wait for process and drive state transitions.
	go func() {
		result := exec.Wait()
		stdout, stderr := exec.Output()

		info := &pb.ProcessInfo{
			Pid:          int32(pid),
			ExitCode:     int32(result.ExitCode),
			StdoutTail:   stdout,
			StderrTail:   stderr,
			ErrorMessage: result.ErrorMessage,
			RuntimeMs:    result.RuntimeMs,
			TimedOut:     result.TimedOut,
		}
		s.sm.SetProcessInfo(info)

		if s.sm.State() == pb.AgentState_AGENT_STATE_RUNNING {
			if result.ExitCode == 0 && !result.TimedOut && result.ErrorMessage == "" {
				if _, err := s.sm.Transition(ActionComplete); err != nil {
					log.Printf("state transition to COMPLETED failed: %v", err)
				}
			} else {
				if _, err := s.sm.Transition(ActionFail); err != nil {
					log.Printf("state transition to FAILED failed: %v", err)
				}
			}
		}
	}()

	return &pb.ExecuteResponse{Pid: int32(pid)}, nil
}

func (s *Server) Kill(_ context.Context, _ *pb.KillRequest) (*pb.KillResponse, error) {
	state := s.sm.State()
	if state != pb.AgentState_AGENT_STATE_RUNNING {
		return &pb.KillResponse{WasRunning: false}, nil
	}

	s.mu.Lock()
	exec := s.executor
	s.mu.Unlock()

	if exec != nil {
		if err := exec.Kill(); err != nil {
			log.Printf("kill error: %v", err)
		}
	}

	if _, err := s.sm.Transition(ActionKill); err != nil {
		return &pb.KillResponse{WasRunning: false}, nil
	}

	return &pb.KillResponse{WasRunning: true}, nil
}

func (s *Server) Status(_ context.Context, _ *pb.StatusRequest) (*pb.StatusResponse, error) {
	state := s.sm.State()
	resp := &pb.StatusResponse{
		State:      state,
		BinaryPath: s.sm.BinaryPath(),
	}

	s.mu.Lock()
	exec := s.executor
	s.mu.Unlock()

	// Include log file paths so the user can inspect them directly.
	if exec != nil {
		resp.StdoutLogPath, resp.StderrLogPath = exec.LogPaths()
	}

	switch {
	case state == pb.AgentState_AGENT_STATE_RUNNING && exec != nil:
		// Live status: read output files from disk for fresh data.
		stdout, stderr := exec.Output()
		resp.ProcessInfo = &pb.ProcessInfo{
			Pid:        int32(exec.PID()),
			RuntimeMs:  time.Since(exec.StartTime()).Milliseconds(),
			StdoutTail: stdout,
			StderrTail: stderr,
		}

	default:
		// Terminal or idle state: use stored ProcessInfo, but re-read
		// output files if available (they persist on disk).
		if info := s.sm.ProcessInfo(); info != nil {
			resp.ProcessInfo = info
			// Refresh output from files in case stored snapshot missed data.
			if exec != nil {
				stdout, stderr := exec.Output()
				resp.ProcessInfo.StdoutTail = stdout
				resp.ProcessInfo.StderrTail = stderr
			}
		}
	}

	return resp, nil
}

func (s *Server) Reset(_ context.Context, _ *pb.ResetRequest) (*pb.ResetResponse, error) {
	prevState := s.sm.State()

	if _, err := s.sm.Transition(ActionReset); err != nil {
		return nil, status.Errorf(codes.Internal, "reset: %v", err)
	}

	s.mu.Lock()
	exec := s.executor
	s.executor = nil
	s.mu.Unlock()

	if prevState == pb.AgentState_AGENT_STATE_RUNNING && exec != nil {
		_ = exec.Kill()
		<-exec.Done()
	}

	if path := s.sm.BinaryPath(); path != "" {
		_ = s.storage.Remove(path)
	}

	s.sm.Reset()

	return &pb.ResetResponse{PreviousState: prevState}, nil
}
