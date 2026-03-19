package server

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"

	pb "mythicd/gen/mythicd/v1"
	"mythicd/internal/config"
)

const version = "0.1.0"

type Handler struct {
	pb.UnimplementedMythicDaemonServer
	cfg config.ServerConfig
}

func NewHandler(cfg config.ServerConfig) *Handler {
	return &Handler{cfg: cfg}
}

func (h *Handler) Ping(_ context.Context, _ *pb.PingRequest) (*pb.PingResponse, error) {
	return &pb.PingResponse{
		Version:      version,
		MythicCliPath: h.cfg.MythicCLI,
		MythicDir:    h.cfg.MythicDir,
	}, nil
}

func (h *Handler) Upload(stream pb.MythicDaemon_UploadServer) error {
	var buf bytes.Buffer
	var agentName string

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("recv chunk: %w", err)
		}
		if agentName == "" {
			agentName = chunk.AgentName
		}
		buf.Write(chunk.Data)
	}

	if agentName == "" {
		return fmt.Errorf("no agent name provided")
	}

	destDir := fmt.Sprintf("%s/%s", h.cfg.StagingDir, agentName)
	bytesRead, err := ExtractTarGz(&buf, destDir)
	if err != nil {
		return fmt.Errorf("extract: %w", err)
	}

	return stream.SendAndClose(&pb.UploadResponse{
		ExtractPath:   destDir,
		BytesReceived: bytesRead,
	})
}

func (h *Handler) Exec(req *pb.ExecRequest, stream pb.MythicDaemon_ExecServer) error {
	args, err := h.operationArgs(req.Operation, req.AgentName)
	if err != nil {
		return err
	}

	exitCode, err := StreamCommand(stream.Context(), h.cfg.MythicDir, h.cfg.MythicCLI, args, func(line string, isStderr bool) error {
		return stream.Send(&pb.ExecOutput{Line: line, IsStderr: isStderr})
	})
	if err != nil {
		return fmt.Errorf("exec %v: %w", args, err)
	}

	return stream.Send(&pb.ExecOutput{Done: true, ExitCode: int32(exitCode)})
}

func (h *Handler) Logs(req *pb.LogsRequest, stream pb.MythicDaemon_LogsServer) error {
	containerName := req.AgentName

	args := []string{"logs"}
	if req.Tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", req.Tail))
	}
	if req.Follow {
		args = append(args, "-f")
	}
	args = append(args, containerName)

	exitCode, err := StreamCommand(stream.Context(), "", "docker", args, func(line string, isStderr bool) error {
		return stream.Send(&pb.ExecOutput{Line: line, IsStderr: isStderr})
	})
	if err != nil {
		return fmt.Errorf("docker logs: %w", err)
	}

	return stream.Send(&pb.ExecOutput{Done: true, ExitCode: int32(exitCode)})
}

func (h *Handler) Status(_ context.Context, _ *pb.StatusRequest) (*pb.StatusResponse, error) {
	cmd := exec.Command("docker", "ps", "--format", "{{.Names}}\t{{.Status}}\t{{.Image}}\t{{.Ports}}")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("docker ps: %w", err)
	}

	var containers []*pb.ContainerInfo
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 4)
		ci := &pb.ContainerInfo{Name: parts[0]}
		if len(parts) > 1 {
			ci.Status = parts[1]
		}
		if len(parts) > 2 {
			ci.Image = parts[2]
		}
		if len(parts) > 3 {
			ci.Ports = parts[3]
		}
		containers = append(containers, ci)
	}

	return &pb.StatusResponse{Containers: containers}, nil
}

func (h *Handler) Deploy(stream pb.MythicDaemon_DeployServer) error {
	// Phase 1: Receive config
	first, err := stream.Recv()
	if err != nil {
		return fmt.Errorf("recv config: %w", err)
	}
	cfg := first.GetConfig()
	if cfg == nil {
		return fmt.Errorf("first message must be DeployConfig")
	}
	agentName := cfg.AgentName

	// Phase 2: Receive file chunks
	var buf bytes.Buffer
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			return fmt.Errorf("unexpected EOF during upload")
		}
		if err != nil {
			return fmt.Errorf("recv chunk: %w", err)
		}
		if msg.GetUploadDone() {
			break
		}
		buf.Write(msg.GetChunk())
	}

	destDir := fmt.Sprintf("%s/%s", h.cfg.StagingDir, agentName)
	if _, err := ExtractTarGz(&buf, destDir); err != nil {
		return fmt.Errorf("extract: %w", err)
	}

	sendPhase := func(phase string) func(string, bool) error {
		return func(line string, isStderr bool) error {
			return stream.Send(&pb.DeployResponse{
				Phase:    phase,
				Line:     line,
				IsStderr: isStderr,
			})
		}
	}

	// Phase 3: Install, Build, Start
	phases := []struct {
		name string
		op   pb.Operation
	}{
		{"INSTALL", pb.Operation_OPERATION_INSTALL},
		{"BUILD", pb.Operation_OPERATION_BUILD},
		{"START", pb.Operation_OPERATION_START},
	}

	for _, p := range phases {
		args, err := h.operationArgs(p.op, agentName)
		if err != nil {
			return err
		}

		exitCode, err := StreamCommand(stream.Context(), h.cfg.MythicDir, h.cfg.MythicCLI, args, sendPhase(p.name))
		if err != nil {
			return fmt.Errorf("%s: %w", p.name, err)
		}

		if err := stream.Send(&pb.DeployResponse{
			Phase:     p.name,
			PhaseDone: true,
			ExitCode:  int32(exitCode),
		}); err != nil {
			return err
		}

		if exitCode != 0 {
			return fmt.Errorf("%s failed with exit code %d", p.name, exitCode)
		}
	}

	return stream.Send(&pb.DeployResponse{DeployDone: true})
}

func (h *Handler) operationArgs(op pb.Operation, agentName string) ([]string, error) {
	stagingPath := fmt.Sprintf("%s/%s", h.cfg.StagingDir, agentName)

	switch op {
	case pb.Operation_OPERATION_INSTALL:
		return []string{"install", "folder", stagingPath, "-f"}, nil
	case pb.Operation_OPERATION_BUILD:
		return []string{"build", agentName}, nil
	case pb.Operation_OPERATION_START:
		return []string{"start", agentName}, nil
	case pb.Operation_OPERATION_STOP:
		return []string{"stop", agentName}, nil
	case pb.Operation_OPERATION_RESTART:
		return []string{"restart", agentName}, nil
	default:
		return nil, fmt.Errorf("unknown operation: %v", op)
	}
}
