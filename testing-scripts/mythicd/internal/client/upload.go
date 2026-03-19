package client

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	pb "mythicd/gen/mythicd/v1"
)

const chunkSize = 64 * 1024

var excludedDirs = map[string]bool{
	".git":        true,
	"__pycache__": true,
}

var excludedExts = map[string]bool{
	".pyc": true,
}

// TarDirectory creates a tar.gz archive of the given directory in memory.
func TarDirectory(dir string) (*bytes.Buffer, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	baseDir := filepath.Base(dir)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() && excludedDirs[info.Name()] {
			return filepath.SkipDir
		}
		if excludedExts[filepath.Ext(info.Name())] {
			return nil
		}

		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.Join(baseDir, rel)
		// Normalize to forward slashes
		header.Name = strings.ReplaceAll(header.Name, string(os.PathSeparator), "/")

		if err := tw.WriteHeader(header); err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		_, err = io.Copy(tw, f)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", dir, err)
	}

	if err := tw.Close(); err != nil {
		return nil, fmt.Errorf("close tar: %w", err)
	}
	if err := gz.Close(); err != nil {
		return nil, fmt.Errorf("close gzip: %w", err)
	}

	return &buf, nil
}

// UploadAgent tars a directory and streams it to the server.
func UploadAgent(ctx context.Context, daemon pb.MythicDaemonClient, dir string, agentName string) (*pb.UploadResponse, error) {
	buf, err := TarDirectory(dir)
	if err != nil {
		return nil, err
	}

	stream, err := daemon.Upload(ctx)
	if err != nil {
		return nil, fmt.Errorf("open upload stream: %w", err)
	}

	data := buf.Bytes()
	for i := 0; i < len(data); i += chunkSize {
		end := i + chunkSize
		if end > len(data) {
			end = len(data)
		}
		if err := stream.Send(&pb.UploadChunk{
			AgentName: agentName,
			Data:      data[i:end],
		}); err != nil {
			return nil, fmt.Errorf("send chunk: %w", err)
		}
	}

	return stream.CloseAndRecv()
}

// StreamDeploy handles the full deploy flow: stream config + file chunks, then receive phase output.
func StreamDeploy(ctx context.Context, daemon pb.MythicDaemonClient, dir string, agentName string) error {
	buf, err := TarDirectory(dir)
	if err != nil {
		return err
	}

	stream, err := daemon.Deploy(ctx)
	if err != nil {
		return fmt.Errorf("open deploy stream: %w", err)
	}

	// Send config
	if err := stream.Send(&pb.DeployRequest{
		Payload: &pb.DeployRequest_Config{
			Config: &pb.DeployConfig{AgentName: agentName},
		},
	}); err != nil {
		return fmt.Errorf("send config: %w", err)
	}

	// Send file chunks
	data := buf.Bytes()
	totalSize := len(data)
	fmt.Printf("[UPLOAD]  Sending %.1f KB...", float64(totalSize)/1024)
	for i := 0; i < len(data); i += chunkSize {
		end := i + chunkSize
		if end > len(data) {
			end = len(data)
		}
		if err := stream.Send(&pb.DeployRequest{
			Payload: &pb.DeployRequest_Chunk{Chunk: data[i:end]},
		}); err != nil {
			return fmt.Errorf("send chunk: %w", err)
		}
	}

	// Signal upload done
	if err := stream.Send(&pb.DeployRequest{
		Payload: &pb.DeployRequest_UploadDone{UploadDone: true},
	}); err != nil {
		return fmt.Errorf("send upload done: %w", err)
	}
	fmt.Println(" Complete.")

	// Close send side
	if err := stream.CloseSend(); err != nil {
		return fmt.Errorf("close send: %w", err)
	}

	// Receive phase output
	return PrintDeployStream(stream)
}
