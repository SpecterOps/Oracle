package cli

import (
	"context"
	"fmt"

	pb "github.com/labkit/labkit/gen/labkit/v1"
	"github.com/spf13/cobra"
)

func newResetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reset <agent-addr>",
		Short: "Reset agent to idle state",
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
			resp, err := client.Reset(ctx, &pb.ResetRequest{})
			if err != nil {
				return fmt.Errorf("reset: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Reset from %s to IDLE\n", resp.GetPreviousState())
			return nil
		},
	}
}
