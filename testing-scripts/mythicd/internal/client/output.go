package client

import (
	"fmt"
	"io"
	"os"

	pb "mythicd/gen/mythicd/v1"
)

// PrintExecStream receives ExecOutput messages and prints them until done.
// Returns the exit code from the final message.
func PrintExecStream(stream interface{ Recv() (*pb.ExecOutput, error) }) (int, error) {
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			return 0, nil
		}
		if err != nil {
			return -1, err
		}
		if msg.Done {
			return int(msg.ExitCode), nil
		}
		if msg.IsStderr {
			fmt.Fprintln(os.Stderr, msg.Line)
		} else {
			fmt.Println(msg.Line)
		}
	}
}

// PrintDeployStream receives DeployResponse messages and prints them with phase prefixes.
func PrintDeployStream(stream interface{ Recv() (*pb.DeployResponse, error) }) error {
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if msg.DeployDone {
			fmt.Println("Deploy complete.")
			return nil
		}
		if msg.PhaseDone {
			fmt.Printf("[%-7s] Complete (exit %d).\n", msg.Phase, msg.ExitCode)
			if msg.ExitCode != 0 {
				return fmt.Errorf("%s failed with exit code %d", msg.Phase, msg.ExitCode)
			}
			continue
		}
		prefix := fmt.Sprintf("[%-7s]", msg.Phase)
		if msg.IsStderr {
			fmt.Fprintf(os.Stderr, "%s %s\n", prefix, msg.Line)
		} else {
			fmt.Printf("%s %s\n", prefix, msg.Line)
		}
	}
}
