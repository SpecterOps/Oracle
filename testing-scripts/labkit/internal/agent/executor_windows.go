//go:build windows

package agent

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type windowsExecutor struct {
	cmd        *exec.Cmd
	stdoutPath string
	stderrPath string
	stdoutFile *os.File
	stderrFile *os.File
	resultCh   chan ProcessResult
	doneCh     chan struct{}
	startTime  time.Time
	timedOut   atomic.Bool
	jobHandle  windows.Handle
}

func NewExecutor(logDir string) Executor {
	return &windowsExecutor{
		stdoutPath: filepath.Join(logDir, "stdout.log"),
		stderrPath: filepath.Join(logDir, "stderr.log"),
	}
}

func (e *windowsExecutor) Start(binaryPath string, args []string, env []string, timeout time.Duration) (int, error) {
	e.resultCh = make(chan ProcessResult, 1)
	e.doneCh = make(chan struct{})
	e.timedOut.Store(false)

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
	e.cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}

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

	// Create a Job Object and assign the process to it.
	if err := e.createJobObject(); err != nil {
		_ = e.cmd.Process.Kill()
		e.stdoutFile.Close()
		e.stderrFile.Close()
		return 0, fmt.Errorf("create job object: %w", err)
	}

	// Timeout goroutine.
	if timeout > 0 {
		go func() {
			select {
			case <-time.After(timeout):
				e.timedOut.Store(true)
				_ = e.Kill()
			case <-e.doneCh:
			}
		}()
	}

	// Wait goroutine.
	go func() {
		err := e.cmd.Wait()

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
			} else {
				result.ExitCode = -1
				result.ErrorMessage = err.Error()
			}
		}

		if e.jobHandle != 0 {
			windows.CloseHandle(e.jobHandle)
		}

		e.resultCh <- result
	}()

	return pid, nil
}

func (e *windowsExecutor) createJobObject() error {
	handle, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	e.jobHandle = handle

	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}

	_, err = windows.SetInformationJobObject(
		handle,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		windows.CloseHandle(handle)
		return err
	}

	processHandle, err := windows.OpenProcess(
		windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE,
		false,
		uint32(e.cmd.Process.Pid),
	)
	if err != nil {
		windows.CloseHandle(handle)
		return err
	}
	defer windows.CloseHandle(processHandle)

	err = windows.AssignProcessToJobObject(handle, processHandle)
	if err != nil {
		windows.CloseHandle(handle)
		return err
	}

	return nil
}

func (e *windowsExecutor) Kill() error {
	if e.jobHandle != 0 {
		return windows.TerminateJobObject(e.jobHandle, 1)
	}
	if e.cmd != nil && e.cmd.Process != nil {
		return e.cmd.Process.Kill()
	}
	return fmt.Errorf("no process to kill")
}

func (e *windowsExecutor) Wait() ProcessResult {
	return <-e.resultCh
}

func (e *windowsExecutor) Output() (stdout, stderr []byte) {
	return readTail(e.stdoutPath, outputTailSize), readTail(e.stderrPath, outputTailSize)
}

func (e *windowsExecutor) PID() int {
	if e.cmd != nil && e.cmd.Process != nil {
		return e.cmd.Process.Pid
	}
	return 0
}

func (e *windowsExecutor) StartTime() time.Time {
	return e.startTime
}

func (e *windowsExecutor) Done() <-chan struct{} {
	return e.doneCh
}

func (e *windowsExecutor) LogPaths() (string, string) {
	return e.stdoutPath, e.stderrPath
}
