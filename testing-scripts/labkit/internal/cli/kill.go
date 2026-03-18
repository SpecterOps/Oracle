package cli

import (
	"context"
	"fmt"

	pb "github.com/labkit/labkit/gen/labkit/v1"
	"github.com/spf13/cobra"
)

func newKillCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "kill <agent-addr>",
		Short: "Kill the running process on the agent",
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
			resp, err := client.Kill(ctx, &pb.KillRequest{})
			if err != nil {
				return fmt.Errorf("kill: %w", err)
			}

			if resp.GetWasRunning() {
				fmt.Fprintln(cmd.OutOrStdout(), "Process killed")
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), "No process was running")
			}
			return nil
		},
	}
}
