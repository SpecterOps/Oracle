package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Storage manages the temporary directory and binary slot for the agent.
type Storage struct {
	tempDir string
}

// NewStorage creates a new temp directory for binary storage.
func NewStorage() (*Storage, error) {
	dir, err := os.MkdirTemp("", "labagent-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	return &Storage{tempDir: dir}, nil
}

// Store writes data to a file in the temp directory with the given filename.
// On Unix, the file is made executable. Returns the full path.
func (s *Storage) Store(filename string, data []byte) (string, error) {
	path := filepath.Join(s.tempDir, filename)

	if err := os.WriteFile(path, data, 0600); err != nil {
		return "", fmt.Errorf("write binary: %w", err)
	}

	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0700); err != nil {
			return "", fmt.Errorf("chmod binary: %w", err)
		}
	}

	return path, nil
}

// Remove deletes the binary at the given path.
func (s *Storage) Remove(path string) error {
	if path == "" {
		return nil
	}
	return os.Remove(path)
}

// Cleanup removes the entire temp directory.
func (s *Storage) Cleanup() error {
	if s.tempDir == "" {
		return nil
	}
	return os.RemoveAll(s.tempDir)
}

// TempDir returns the temp directory path.
func (s *Storage) TempDir() string {
	return s.tempDir
}
