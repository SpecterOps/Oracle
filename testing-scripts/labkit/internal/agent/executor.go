package agent

import (
	"io"
	"os"
	"time"
)

const outputTailSize = 64 * 1024 // 64KB max returned per stream

// ProcessResult holds the outcome of a completed subprocess.
type ProcessResult struct {
	ExitCode     int
	ErrorMessage string
	RuntimeMs    int64
	TimedOut     bool
}

// Executor manages subprocess lifecycle with platform-specific isolation.
type Executor interface {
	// Start launches the binary with the given arguments, environment, and timeout.
	// Returns the PID of the started process.
	Start(binaryPath string, args []string, env []string, timeout time.Duration) (int, error)

	// Kill terminates the running process and its entire process tree.
	Kill() error

	// Wait blocks until the process exits and returns the result.
	Wait() ProcessResult

	// Output returns the tail of captured stdout and stderr by reading from
	// the on-disk log files. Safe to call while the process is running.
	Output() (stdout, stderr []byte)

	// PID returns the process ID of the running subprocess.
	PID() int

	// StartTime returns when the subprocess was started.
	StartTime() time.Time

	// Done returns a channel that is closed when the process has exited
	// and the result is available. Safe to call from multiple goroutines.
	Done() <-chan struct{}

	// LogPaths returns the paths to the stdout and stderr log files.
	LogPaths() (stdoutPath, stderrPath string)
}

// readTail reads the last maxBytes bytes from the file at path.
// Returns nil if the file doesn't exist or is empty.
func readTail(path string, maxBytes int) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil || stat.Size() == 0 {
		return nil
	}

	size := stat.Size()
	readSize := size
	if readSize > int64(maxBytes) {
		readSize = int64(maxBytes)
	}

	offset := size - readSize
	buf := make([]byte, readSize)
	n, err := f.ReadAt(buf, offset)
	if err != nil && err != io.EOF {
		return nil
	}
	return buf[:n]
}
