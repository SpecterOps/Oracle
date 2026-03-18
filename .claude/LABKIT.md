# LabKit — Cross-Platform Binary Testing Toolkit

LabKit is a toolkit for testing binaries against a lab environment of hosts. A central CLI (`labctl`) communicates via gRPC with lightweight agents (`labagent`) running on Windows, macOS, and Linux. The critical design constraint: payloads are crash-prone, so the agent uses subprocess isolation to guarantee it never crashes due to a payload failure.

## Architecture

```
┌──────────┐     gRPC (plaintext)     ┌───────────┐
│  labctl  │ ◄──────────────────────► │  labagent │
│  (CLI)   │                          │  (agent)  │
└──────────┘                          └─────┬─────┘
                                            │
                                      ┌─────▼─────┐
                                      │  payload   │  ← subprocess isolation
                                      │ (uploaded  │    (process groups / Job Objects)
                                      │  binary)   │
                                      └───────────┘
```

- **Single binary slot**: each agent holds one binary at a time
- **Ephemeral state**: binary is stored in a temp directory, gone on restart
- **Plaintext gRPC**: local lab tool, no TLS

## Project Structure

```
labkit/
├── proto/labkit/v1/agent.proto       # gRPC service definition (5 RPCs)
├── gen/labkit/v1/                     # Generated protobuf/gRPC Go code
├── cmd/
│   ├── labctl/main.go                # CLI entrypoint
│   └── labagent/main.go              # Agent entrypoint
├── internal/
│   ├── agent/
│   │   ├── server.go                 # gRPC server implementation
│   │   ├── state.go                  # State machine (mutex-protected)
│   │   ├── executor.go               # Executor interface + readTail helper
│   │   ├── executor_unix.go          # Unix: process groups + SIGKILL
│   │   ├── executor_windows.go       # Windows: Job Objects
│   │   ├── env.go                    # Environment variable merging
│   │   ├── storage.go                # Temp-dir binary slot
│   │   └── ringbuffer.go             # Bounded output capture (utility)
│   └── cli/
│       ├── root.go                   # Cobra root command + dial helper
│       ├── upload.go                 # Upload subcommand
│       ├── execute.go                # Exec subcommand
│       ├── kill.go                   # Kill subcommand
│       ├── status.go                 # Status subcommand
│       └── reset.go                  # Reset subcommand
├── Makefile
├── buf.yaml / buf.gen.yaml           # Buf protobuf tooling config
├── go.mod / go.sum
└── LABKIT.md                         # This file
```

## State Machine

The agent tracks a single lifecycle via `internal/agent/state.go`:

```
                    ┌─────────────────────────────────────┐
                    │           Reset (any state)          │
                    ▼                                      │
               ┌────────┐     Upload      ┌──────────┐    │
               │  IDLE  │ ──────────────► │ UPLOADED  │    │
               └────────┘                 └─────┬─────┘    │
                                                │ Execute   │
                                                ▼           │
                                          ┌─────────┐      │
                                    ┌─────│ RUNNING  │──────┘
                                    │     └────┬─────┘
                              Kill  │     exit │ exit!=0
                                    │     == 0 │ /signal
                              ┌─────▼──┐  ┌───▼────┐  ┌────────┐
                              │ KILLED │  │COMPLETED│  │ FAILED │
                              └────────┘  └────────┘  └────────┘
                                    │          │           │
                                    └──────────┴───────────┘
                                     Upload / Execute / Reset
```

**Valid transitions:**
- `IDLE → Upload → UPLOADED`
- `UPLOADED → Execute → RUNNING`, `Upload → UPLOADED`, `Reset → IDLE`
- `RUNNING → Complete → COMPLETED`, `Fail → FAILED`, `Kill → KILLED`, `Reset → IDLE`
- `COMPLETED/FAILED/KILLED → Upload → UPLOADED`, `Execute → RUNNING`, `Reset → IDLE`

**Rejected (returns error):**
- `RUNNING → Upload` or `RUNNING → Execute`
- `IDLE → Execute`, `IDLE → Kill`

## gRPC API

Defined in `proto/labkit/v1/agent.proto`. Service: `AgentService`.

| RPC | Type | Description |
|-----|------|-------------|
| `Upload` | Client-streaming | First message: metadata (filename, size). Subsequent: byte chunks (64KB each). Returns SHA256 + bytes received. |
| `Execute` | Unary | Fire-and-poll. Takes args, env map, timeout_seconds. Returns PID immediately. |
| `Kill` | Unary | Kills running process + tree. Returns `was_running` bool. |
| `Status` | Unary | Returns state, binary path, process info (PID, exit code, runtime, stdout/stderr tails, timed_out), and log file paths. |
| `Reset` | Unary | Kills if running, deletes binary, returns to IDLE. Returns previous state. |

### Key Messages

- **`AgentState`** enum: `IDLE`, `UPLOADED`, `RUNNING`, `COMPLETED`, `FAILED`, `KILLED`
- **`ProcessInfo`**: pid, exit_code, stdout_tail (bytes), stderr_tail (bytes), error_message, runtime_ms, timed_out
- **`StatusResponse`**: state, binary_path, process_info, stdout_log_path, stderr_log_path

## CLI Usage

```bash
# Upload a binary to the agent
labctl upload <agent-addr> <local-path>

# Execute with optional timeout and environment variables
labctl exec <agent-addr> [--timeout-seconds N] [--env K=V] [-- args...]

# Check status (human-readable or JSON)
labctl status <agent-addr> [--json]

# Kill running process
labctl kill <agent-addr>

# Reset agent to idle (kills process, deletes binary)
labctl reset <agent-addr>
```

Global flag: `--timeout` (gRPC call deadline, default 30s)

## Agent Usage

```bash
labagent --listen 0.0.0.0:9090
labagent --version
```

Graceful shutdown on SIGINT/SIGTERM: kills running payload, cleans up temp directory.

## Subprocess Isolation

### Output Capture

Stdout and stderr are captured to **log files** (`stdout.log`, `stderr.log`) in the agent's temp directory. The child process writes directly to `*os.File` handles — no pipes involved. On each `Status` call, the agent reads the tail (last 64KB) of these files from disk.

**Important for payload authors:** When stdout is redirected to a file (not a terminal), the C runtime uses **full buffering**. Output from `printf` won't appear until the 4KB CRT buffer fills or the process exits. To get real-time output, payloads must flush explicitly:

```c
printf("status update\n");
fflush(stdout);       // required for real-time visibility
```

Or disable buffering at startup:
```c
setvbuf(stdout, NULL, _IONBF, 0);  // all writes go through immediately
```

Go binaries don't have this issue — `fmt.Print` writes directly without CRT buffering.

### Unix (`executor_unix.go`)

- Process group isolation: `Setpgid: true`
- Kill: `syscall.Kill(-pgid, SIGKILL)` — kills entire process tree
- Timeout: goroutine sends SIGKILL after deadline

### Windows (`executor_windows.go`)

- `CREATE_NEW_PROCESS_GROUP` creation flag
- Job Objects with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` — kills entire process tree when job handle is closed
- Kill: `TerminateJobObject`
- Process assigned to job immediately after `cmd.Start()`

### Environment Variables

When the user passes `--env K=V`, the executor **merges** those vars into the parent's environment (`os.Environ()`). This preserves `PATH`, `SYSTEMROOT`, `HOME`, etc. Case-insensitive key matching ensures Windows compatibility (e.g., `Path` vs `PATH`). When no custom vars are specified, `cmd.Env` is left nil so the child inherits the parent's environment directly.

## Storage

`internal/agent/storage.go` manages a temp directory (`os.MkdirTemp("", "labagent-*")`):

- **Upload**: writes binary to temp dir, `chmod 0700` on Unix
- **Log files**: `stdout.log` and `stderr.log` created per execution in the same temp dir
- **Reset**: removes binary and log files
- **Shutdown**: `os.RemoveAll` on the entire temp dir

## Concurrency

- **State machine**: `sync.Mutex`-protected; all transitions are atomic
- **Server.executor**: protected by a separate `sync.Mutex`; the Execute wait goroutine captures the executor into a local variable to avoid racing with Reset
- **Reset while running**: transitions state first (prevents the wait goroutine from racing), then kills the process and waits on `executor.Done()` (a channel, not `Wait()`) to avoid consuming the result that the wait goroutine needs
- **Upload while running**: `CanTransition()` check happens before any stream messages are consumed, giving the client a clean `FailedPrecondition` error instead of a mid-stream EOF
- **Kill vs natural exit**: mutex serializes transitions; if Kill sees non-RUNNING state, returns `was_running=false`

## Building

```bash
# Prerequisites: Go 1.22+, buf CLI

# Generate protobuf code
make proto

# Build CLI (host platform)
make build-cli

# Build agent for all platforms
make build-agent

# Build agent for specific platform
GOOS=windows GOARCH=amd64 go build -o dist/labagent.exe ./cmd/labagent/

# Run tests
make test
```

Cross-compilation targets: `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`.

Version injection: `go build -ldflags "-X main.version=v1.0.0" ./cmd/labagent/`

## Dependencies

| Dependency | Reason |
|---|---|
| `google.golang.org/grpc` | gRPC runtime |
| `google.golang.org/protobuf` | Protobuf runtime |
| `github.com/spf13/cobra` | Multi-subcommand CLI |
| `golang.org/x/sys` | Windows Job Object APIs (Windows build only) |

## Testing

26 tests total, all race-free (`go test -race`):

| Category | Tests | What they verify |
|---|---|---|
| RingBuffer | 8 | Write, overflow, wrap-around, reset, exact fit |
| State machine | 11 | All valid transitions, all invalid transitions, metadata storage |
| mergeEnv | 4 | New vars, override existing, case-insensitive, no-op |
| Integration | 8 | Upload+execute+status, live status (PID/runtime/output while running), crash recovery, timeout, kill, reset, reset-while-running, upload-while-running |

Integration tests compile real Go binaries on-the-fly and run them through a full gRPC server.

## Known Limitations

| Limitation | Workaround |
|---|---|
| C stdout buffering when redirected to file | Add `fflush(stdout)` or `setvbuf(stdout, NULL, _IONBF, 0)` in the payload |
| ConPTY not implemented (would give C apps line-buffered stdout automatically) | Use explicit fflush in payloads |
| Single binary slot per agent | Reset between different payloads |
| No TLS | Use in trusted lab networks only |
| No authentication | Use in trusted lab networks only |
| stdout/stderr log files not auto-rotated | Reset clears them; they're bounded by payload lifetime |
