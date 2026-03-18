package agent

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	pb "github.com/labkit/labkit/gen/labkit/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// buildTestBinary compiles a small Go program from source and returns its path.
func buildTestBinary(t *testing.T, name, source string) string {
	t.Helper()
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "main.go")
	if err := os.WriteFile(srcPath, []byte(source), 0644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	binName := name
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(dir, binName)
	cmd := exec.Command("go", "build", "-o", binPath, srcPath)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build %s: %v\n%s", name, err, out)
	}
	return binPath
}

// startTestServer starts a gRPC server on a random port and returns the client connection and cleanup func.
func startTestServer(t *testing.T) (pb.AgentServiceClient, func()) {
	t.Helper()

	storage, err := NewStorage()
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}

	srv := grpc.NewServer()
	agentServer := NewServer(storage)
	pb.RegisterAgentServiceServer(srv, agentServer)

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	go srv.Serve(lis)

	conn, err := grpc.NewClient(lis.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	client := pb.NewAgentServiceClient(conn)
	cleanup := func() {
		conn.Close()
		srv.Stop()
		storage.Cleanup()
	}
	return client, cleanup
}

func uploadBinary(t *testing.T, client pb.AgentServiceClient, binPath string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	data, err := os.ReadFile(binPath)
	if err != nil {
		t.Fatalf("read binary: %v", err)
	}

	stream, err := client.Upload(ctx)
	if err != nil {
		t.Fatalf("start upload: %v", err)
	}

	// Send metadata.
	if err := stream.Send(&pb.UploadRequest{
		Payload: &pb.UploadRequest_Metadata{
			Metadata: &pb.UploadMetadata{
				Filename:     filepath.Base(binPath),
				ExpectedSize: int64(len(data)),
			},
		},
	}); err != nil {
		t.Fatalf("send metadata: %v", err)
	}

	// Send chunks.
	chunkSize := 64 * 1024
	for i := 0; i < len(data); i += chunkSize {
		end := i + chunkSize
		if end > len(data) {
			end = len(data)
		}
		if err := stream.Send(&pb.UploadRequest{
			Payload: &pb.UploadRequest_Chunk{
				Chunk: data[i:end],
			},
		}); err != nil {
			t.Fatalf("send chunk: %v", err)
		}
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		t.Fatalf("close upload: %v", err)
	}
	if resp.GetBytesReceived() != int64(len(data)) {
		t.Fatalf("bytes received = %d, want %d", resp.GetBytesReceived(), len(data))
	}
}

func pollStatus(t *testing.T, client pb.AgentServiceClient, wantStates []pb.AgentState, timeout time.Duration) *pb.StatusResponse {
	t.Helper()
	deadline := time.Now().Add(timeout)
	wantSet := make(map[pb.AgentState]bool)
	for _, s := range wantStates {
		wantSet[s] = true
	}
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		resp, err := client.Status(ctx, &pb.StatusRequest{})
		cancel()
		if err != nil {
			t.Fatalf("status: %v", err)
		}
		if wantSet[resp.GetState()] {
			return resp
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for states %v", wantStates)
	return nil
}

func TestIntegration_UploadExecuteStatus(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	client, cleanup := startTestServer(t)
	defer cleanup()

	// Build a test binary that prints and exits 0.
	bin := buildTestBinary(t, "hello", `
package main

import "fmt"

func main() {
	fmt.Println("hello from labkit")
}
`)

	uploadBinary(t, client, bin)

	// Check status is UPLOADED.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	statusResp, err := client.Status(ctx, &pb.StatusRequest{})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if statusResp.GetState() != pb.AgentState_AGENT_STATE_UPLOADED {
		t.Fatalf("state = %s, want UPLOADED", statusResp.GetState())
	}

	// Execute.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	execResp, err := client.Execute(ctx2, &pb.ExecuteRequest{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if execResp.GetPid() == 0 {
		t.Fatal("expected non-zero PID")
	}

	// Poll until completed.
	finalStatus := pollStatus(t, client, []pb.AgentState{pb.AgentState_AGENT_STATE_COMPLETED}, 10*time.Second)
	if finalStatus.GetProcessInfo().GetExitCode() != 0 {
		t.Fatalf("exit code = %d, want 0", finalStatus.GetProcessInfo().GetExitCode())
	}
	if got := string(finalStatus.GetProcessInfo().GetStdoutTail()); got == "" {
		t.Fatal("expected stdout output")
	}
}

func TestIntegration_EnvInheritance(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	client, cleanup := startTestServer(t)
	defer cleanup()

	// Build a binary that prints both a parent env var (PATH) and a user-specified one.
	bin := buildTestBinary(t, "envcheck", `
package main

import (
	"fmt"
	"os"
)

func main() {
	path := os.Getenv("PATH")
	custom := os.Getenv("LABKIT_TEST")
	if path == "" {
		fmt.Println("PATH is empty!")
		os.Exit(1)
	}
	fmt.Printf("PATH=%s\n", path)
	fmt.Printf("LABKIT_TEST=%s\n", custom)
}
`)

	uploadBinary(t, client, bin)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := client.Execute(ctx, &pb.ExecuteRequest{
		Env: map[string]string{"LABKIT_TEST": "hello"},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	finalStatus := pollStatus(t, client, []pb.AgentState{pb.AgentState_AGENT_STATE_COMPLETED}, 10*time.Second)
	info := finalStatus.GetProcessInfo()
	if info.GetExitCode() != 0 {
		t.Fatalf("exit code = %d, stderr = %s", info.GetExitCode(), string(info.GetStderrTail()))
	}
	stdout := string(info.GetStdoutTail())
	if !strings.Contains(stdout, "LABKIT_TEST=hello") {
		t.Fatalf("expected LABKIT_TEST=hello in stdout, got: %s", stdout)
	}
	if strings.Contains(stdout, "PATH is empty") {
		t.Fatal("PATH was empty — env inheritance is broken")
	}
	t.Logf("env output: %s", stdout)
}

func TestIntegration_LiveStatus(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	client, cleanup := startTestServer(t)
	defer cleanup()

	// Build a binary that runs for a few seconds and prints output.
	bin := buildTestBinary(t, "liveout", `
package main

import (
	"fmt"
	"time"
)

func main() {
	for i := 0; i < 5; i++ {
		fmt.Printf("tick %d\n", i)
		time.Sleep(500 * time.Millisecond)
	}
}
`)

	uploadBinary(t, client, bin)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := client.Execute(ctx, &pb.ExecuteRequest{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	// Wait a moment for the process to start and produce output.
	time.Sleep(800 * time.Millisecond)

	// Poll status while RUNNING — should have PID and runtime.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel2()
	resp, err := client.Status(ctx2, &pb.StatusRequest{})
	if err != nil {
		t.Fatalf("status: %v", err)
	}

	if resp.GetState() != pb.AgentState_AGENT_STATE_RUNNING {
		t.Fatalf("state = %s, want RUNNING (process may have finished too fast)", resp.GetState())
	}

	info := resp.GetProcessInfo()
	if info == nil {
		t.Fatal("expected process info while running")
	}
	if info.GetPid() == 0 {
		t.Fatal("expected non-zero PID while running")
	}
	if info.GetRuntimeMs() == 0 {
		t.Fatal("expected non-zero runtime while running")
	}
	if len(info.GetStdoutTail()) == 0 {
		t.Fatal("expected stdout output while running")
	}

	t.Logf("live status: pid=%d runtime=%dms stdout=%q", info.GetPid(), info.GetRuntimeMs(), string(info.GetStdoutTail()))

	// Let it finish.
	pollStatus(t, client, []pb.AgentState{pb.AgentState_AGENT_STATE_COMPLETED}, 10*time.Second)
}

func TestIntegration_CrashBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	client, cleanup := startTestServer(t)
	defer cleanup()

	// Build a binary that exits with code 1.
	bin := buildTestBinary(t, "crash", `
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "something went wrong")
	os.Exit(1)
}
`)

	uploadBinary(t, client, bin)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := client.Execute(ctx, &pb.ExecuteRequest{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	finalStatus := pollStatus(t, client, []pb.AgentState{pb.AgentState_AGENT_STATE_FAILED}, 10*time.Second)
	if finalStatus.GetProcessInfo().GetExitCode() != 1 {
		t.Fatalf("exit code = %d, want 1", finalStatus.GetProcessInfo().GetExitCode())
	}

	// Agent should still be responsive — verify we can reset.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	_, err = client.Reset(ctx2, &pb.ResetRequest{})
	if err != nil {
		t.Fatalf("reset after crash: %v", err)
	}
}

func TestIntegration_Timeout(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	client, cleanup := startTestServer(t)
	defer cleanup()

	// Build a binary that sleeps forever.
	bin := buildTestBinary(t, "sleeper", `
package main

import "time"

func main() {
	time.Sleep(time.Hour)
}
`)

	uploadBinary(t, client, bin)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := client.Execute(ctx, &pb.ExecuteRequest{
		TimeoutSeconds: 2,
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	finalStatus := pollStatus(t, client, []pb.AgentState{
		pb.AgentState_AGENT_STATE_FAILED,
		pb.AgentState_AGENT_STATE_KILLED,
	}, 15*time.Second)
	info := finalStatus.GetProcessInfo()
	if info == nil {
		t.Fatal("expected process info")
	}
	// The process may or may not have timed_out set depending on race,
	// but it should be in a terminal state with non-zero exit.
	if info.GetExitCode() == 0 && !info.GetTimedOut() {
		t.Fatal("expected non-zero exit or timed_out flag")
	}
}

func TestIntegration_Kill(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	client, cleanup := startTestServer(t)
	defer cleanup()

	bin := buildTestBinary(t, "longrun", fmt.Sprintf(`
package main

import "time"

func main() {
	time.Sleep(%d * time.Second)
}
`, 300))

	uploadBinary(t, client, bin)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := client.Execute(ctx, &pb.ExecuteRequest{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	// Wait briefly for process to start.
	time.Sleep(500 * time.Millisecond)

	// Kill it.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	killResp, err := client.Kill(ctx2, &pb.KillRequest{})
	if err != nil {
		t.Fatalf("kill: %v", err)
	}
	if !killResp.GetWasRunning() {
		t.Fatal("expected was_running = true")
	}

	// Should reach KILLED or FAILED state.
	pollStatus(t, client, []pb.AgentState{
		pb.AgentState_AGENT_STATE_KILLED,
		pb.AgentState_AGENT_STATE_FAILED,
	}, 10*time.Second)
}

func TestIntegration_Reset(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	client, cleanup := startTestServer(t)
	defer cleanup()

	bin := buildTestBinary(t, "simple", `
package main

func main() {}
`)

	uploadBinary(t, client, bin)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resetResp, err := client.Reset(ctx, &pb.ResetRequest{})
	if err != nil {
		t.Fatalf("reset: %v", err)
	}
	if resetResp.GetPreviousState() != pb.AgentState_AGENT_STATE_UPLOADED {
		t.Fatalf("previous state = %s, want UPLOADED", resetResp.GetPreviousState())
	}

	// Check we're back to IDLE.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	statusResp, err := client.Status(ctx2, &pb.StatusRequest{})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if statusResp.GetState() != pb.AgentState_AGENT_STATE_IDLE {
		t.Fatalf("state = %s, want IDLE", statusResp.GetState())
	}
}

func TestIntegration_ResetWhileRunning(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	client, cleanup := startTestServer(t)
	defer cleanup()

	bin := buildTestBinary(t, "longrun2", `
package main

import "time"

func main() {
	time.Sleep(5 * time.Minute)
}
`)

	uploadBinary(t, client, bin)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := client.Execute(ctx, &pb.ExecuteRequest{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	// Wait for process to start.
	time.Sleep(500 * time.Millisecond)

	// Reset while running — must return promptly, not hang.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	resetResp, err := client.Reset(ctx2, &pb.ResetRequest{})
	if err != nil {
		t.Fatalf("reset while running: %v", err)
	}
	if resetResp.GetPreviousState() != pb.AgentState_AGENT_STATE_RUNNING {
		t.Fatalf("previous state = %s, want RUNNING", resetResp.GetPreviousState())
	}

	// Should be IDLE now.
	ctx3, cancel3 := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel3()
	statusResp, err := client.Status(ctx3, &pb.StatusRequest{})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if statusResp.GetState() != pb.AgentState_AGENT_STATE_IDLE {
		t.Fatalf("state = %s, want IDLE", statusResp.GetState())
	}
}

func TestIntegration_UploadWhileRunning(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	client, cleanup := startTestServer(t)
	defer cleanup()

	bin := buildTestBinary(t, "longrun3", `
package main

import "time"

func main() {
	time.Sleep(5 * time.Minute)
}
`)

	uploadBinary(t, client, bin)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := client.Execute(ctx, &pb.ExecuteRequest{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	// Wait for process to start.
	time.Sleep(500 * time.Millisecond)

	// Upload while running — should get a clean FailedPrecondition error.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()

	stream, err := client.Upload(ctx2)
	if err != nil {
		t.Fatalf("start upload stream: %v", err)
	}

	// Send metadata — may or may not return error immediately.
	_ = stream.Send(&pb.UploadRequest{
		Payload: &pb.UploadRequest_Metadata{
			Metadata: &pb.UploadMetadata{
				Filename:     "test",
				ExpectedSize: 4,
			},
		},
	})
	_ = stream.Send(&pb.UploadRequest{
		Payload: &pb.UploadRequest_Chunk{Chunk: []byte("test")},
	})

	// In gRPC client-streaming, Send() returns io.EOF when the server
	// rejects early. The real error is only available from CloseAndRecv().
	_, err = stream.CloseAndRecv()
	if err == nil {
		t.Fatal("expected error when uploading while running")
	}

	// Verify it's a FailedPrecondition, not a generic EOF.
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error, got: %v", err)
	}
	if st.Code() != codes.FailedPrecondition {
		t.Fatalf("got error code %s (message: %s), want FailedPrecondition", st.Code(), st.Message())
	}
	t.Logf("upload while running correctly rejected: %v", err)
}
