package cli

import (
	"context"
	"encoding/json"
	"fmt"

	pb "github.com/labkit/labkit/gen/labkit/v1"
	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "status <agent-addr>",
		Short: "Get agent status",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			addr := args[0]

			conn, err := dial(addr)
			if err != nil {
				return fmt.Errorf("connect: %w", err)
			}
			defer conn.Close()

			ctx, cancel := context.WithTimeout(cmd.Context(), grpcTimeout)
			defer cancel()

			client := pb.NewAgentServiceClient(conn)
			resp, err := client.Status(ctx, &pb.StatusRequest{})
			if err != nil {
				return fmt.Errorf("status: %w", err)
			}

			if jsonOutput {
				data, err := json.MarshalIndent(resp, "", "  ")
				if err != nil {
					return fmt.Errorf("marshal: %w", err)
				}
				fmt.Fprintln(cmd.OutOrStdout(), string(data))
				return nil
			}

			fmt.Fprintf(cmd.OutOrStdout(), "State: %s\n", resp.GetState())
			if resp.GetBinaryPath() != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Binary: %s\n", resp.GetBinaryPath())
			}
			if resp.GetStdoutLogPath() != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Stdout Log: %s\n", resp.GetStdoutLogPath())
			}
			if resp.GetStderrLogPath() != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Stderr Log: %s\n", resp.GetStderrLogPath())
			}
			if info := resp.GetProcessInfo(); info != nil {
				fmt.Fprintf(cmd.OutOrStdout(), "PID: %d\n", info.GetPid())
				fmt.Fprintf(cmd.OutOrStdout(), "Exit Code: %d\n", info.GetExitCode())
				fmt.Fprintf(cmd.OutOrStdout(), "Runtime: %dms\n", info.GetRuntimeMs())
				if info.GetTimedOut() {
					fmt.Fprintln(cmd.OutOrStdout(), "Timed Out: yes")
				}
				if info.GetErrorMessage() != "" {
					fmt.Fprintf(cmd.OutOrStdout(), "Error: %s\n", info.GetErrorMessage())
				}
				if len(info.GetStdoutTail()) > 0 {
					fmt.Fprintf(cmd.OutOrStdout(), "Stdout (tail):\n%s\n", string(info.GetStdoutTail()))
				}
				if len(info.GetStderrTail()) > 0 {
					fmt.Fprintf(cmd.OutOrStdout(), "Stderr (tail):\n%s\n", string(info.GetStderrTail()))
				}
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "output in JSON format")
	return cmd
}
