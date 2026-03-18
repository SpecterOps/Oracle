//go:build !windows

package agent

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
)

type unixExecutor struct {
	cmd        *exec.Cmd
	stdoutPath string
	stderrPath string
	stdoutFile *os.File
	stderrFile *os.File
	resultCh   chan ProcessResult
	doneCh     chan struct{}
	startTime  time.Time
	timedOut   atomic.Bool
}

func NewExecutor(logDir string) Executor {
	return &unixExecutor{
		stdoutPath: filepath.Join(logDir, "stdout.log"),
		stderrPath: filepath.Join(logDir, "stderr.log"),
	}
}

func (e *unixExecutor) Start(binaryPath string, args []string, env []string, timeout time.Duration) (int, error) {
	e.resultCh = make(chan ProcessResult, 1)
	e.doneCh = make(chan struct{})
	e.timedOut.Store(false)

	// Create log files for stdout/stderr. Using *os.File avoids pipes entirely —
	// the child writes directly to the file via the OS file handle.
	var err error
	e.stdoutFile, err = os.Create(e.stdoutPath)
	if err != nil {
		return 0, fmt.Errorf("create stdout log: %w", err)
	}
	e.stderrFile, err = os.Create(e.stderrPath)
	if err != nil {
		e.stdoutFile.Close()
		return 0, fmt.Errorf("create stderr log: %w", err)
	}

	e.cmd = exec.Command(binaryPath, args...)
	e.cmd.Stdout = e.stdoutFile
	e.cmd.Stderr = e.stderrFile
	e.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if len(env) > 0 {
		e.cmd.Env = mergeEnv(os.Environ(), env)
	}

	e.startTime = time.Now()
	if err := e.cmd.Start(); err != nil {
		e.stdoutFile.Close()
		e.stderrFile.Close()
		return 0, fmt.Errorf("start process: %w", err)
	}

	pid := e.cmd.Process.Pid

	// Timeout goroutine.
	if timeout > 0 {
		go func() {
			select {
			case <-time.After(timeout):
				e.timedOut.Store(true)
				_ = e.killProcessGroup()
			case <-e.doneCh:
			}
		}()
	}

	// Wait goroutine.
	go func() {
		err := e.cmd.Wait()

		// Close log files so all data is flushed to disk.
		e.stdoutFile.Close()
		e.stderrFile.Close()

		runtimeMs := time.Since(e.startTime).Milliseconds()
		close(e.doneCh)

		result := ProcessResult{
			RuntimeMs: runtimeMs,
			TimedOut:  e.timedOut.Load(),
		}

		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				result.ExitCode = exitErr.ExitCode()
				if exitErr.ExitCode() == -1 {
					result.ErrorMessage = fmt.Sprintf("process killed by signal: %s", exitErr.String())
				}
			} else {
				result.ExitCode = -1
				result.ErrorMessage = err.Error()
			}
		}

		e.resultCh <- result
	}()

	return pid, nil
}

func (e *unixExecutor) Kill() error {
	if e.cmd == nil || e.cmd.Process == nil {
		return fmt.Errorf("no process to kill")
	}
	return e.killProcessGroup()
}

func (e *unixExecutor) Wait() ProcessResult {
	return <-e.resultCh
}

func (e *unixExecutor) Output() (stdout, stderr []byte) {
	return readTail(e.stdoutPath, outputTailSize), readTail(e.stderrPath, outputTailSize)
}

func (e *unixExecutor) PID() int {
	if e.cmd != nil && e.cmd.Process != nil {
		return e.cmd.Process.Pid
	}
	return 0
}

func (e *unixExecutor) StartTime() time.Time {
	return e.startTime
}

func (e *unixExecutor) Done() <-chan struct{} {
	return e.doneCh
}

func (e *unixExecutor) LogPaths() (string, string) {
	return e.stdoutPath, e.stderrPath
}

func (e *unixExecutor) killProcessGroup() error {
	if e.cmd == nil || e.cmd.Process == nil {
		return nil
	}
	pgid, err := syscall.Getpgid(e.cmd.Process.Pid)
	if err != nil {
		return e.cmd.Process.Kill()
	}
	return syscall.Kill(-pgid, syscall.SIGKILL)
}
