package server

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"sync"
	"syscall"
)

// StreamCommand runs a command and calls send for each line of output.
// Returns the exit code and any error starting the command.
func StreamCommand(ctx context.Context, dir string, name string, args []string, send func(line string, isStderr bool) error) (int, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return -1, fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return -1, fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return -1, fmt.Errorf("start command: %w", err)
	}

	var mu sync.Mutex
	safeSend := func(line string, isStderr bool) error {
		mu.Lock()
		defer mu.Unlock()
		return send(line, isStderr)
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if err := safeSend(scanner.Text(), false); err != nil {
				return
			}
		}
	}()

	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			if err := safeSend(scanner.Text(), true); err != nil {
				return
			}
		}
	}()

	wg.Wait()

	exitCode := 0
	if err := cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				exitCode = status.ExitStatus()
			} else {
				exitCode = 1
			}
		} else {
			return -1, fmt.Errorf("wait: %w", err)
		}
	}

	return exitCode, nil
}
