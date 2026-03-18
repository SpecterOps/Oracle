package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	pb "github.com/labkit/labkit/gen/labkit/v1"
	"github.com/spf13/cobra"
)

const chunkSize = 64 * 1024 // 64KB

func newUploadCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "upload <agent-addr> <local-path>",
		Short: "Upload a binary to the agent",
		Args:  cobra.ExactArgs(2),
		RunE:  runUpload,
	}
}

func runUpload(cmd *cobra.Command, args []string) error {
	addr, localPath := args[0], args[1]

	conn, err := dial(addr)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer conn.Close()

	f, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return fmt.Errorf("stat file: %w", err)
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), grpcTimeout)
	defer cancel()

	client := pb.NewAgentServiceClient(conn)
	stream, err := client.Upload(ctx)
	if err != nil {
		return fmt.Errorf("start upload: %w", err)
	}

	// Send metadata first.
	var sendErr error
	if err := stream.Send(&pb.UploadRequest{
		Payload: &pb.UploadRequest_Metadata{
			Metadata: &pb.UploadMetadata{
				Filename:     filepath.Base(localPath),
				ExpectedSize: stat.Size(),
			},
		},
	}); err != nil {
		sendErr = err
	}

	// Send file chunks.
	if sendErr == nil {
		buf := make([]byte, chunkSize)
		for {
			n, readErr := f.Read(buf)
			if n > 0 {
				if err := stream.Send(&pb.UploadRequest{
					Payload: &pb.UploadRequest_Chunk{
						Chunk: buf[:n],
					},
				}); err != nil {
					sendErr = err
					break
				}
			}
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				return fmt.Errorf("read file: %w", readErr)
			}
		}
	}

	// Always call CloseAndRecv to get the real server error.
	// In gRPC client-streaming, when the server rejects early (e.g. state
	// is RUNNING), Send() returns io.EOF — the actual error is only
	// available from CloseAndRecv().
	resp, err := stream.CloseAndRecv()
	if err != nil {
		return fmt.Errorf("upload: %w", err)
	}

	if sendErr != nil {
		return fmt.Errorf("send: %w", sendErr)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Uploaded %d bytes (sha256: %s)\n", resp.GetBytesReceived(), resp.GetSha256())
	return nil
}
