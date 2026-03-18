package cli

import (
	"context"
	"fmt"
	"strings"

	pb "github.com/labkit/labkit/gen/labkit/v1"
	"github.com/spf13/cobra"
)

func newExecCmd() *cobra.Command {
	var (
		timeoutSeconds int32
		envVars        []string
	)

	cmd := &cobra.Command{
		Use:   "exec <agent-addr> [-- args...]",
		Short: "Execute the uploaded binary on the agent",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			addr := args[0]
			var execArgs []string
			if cmd.ArgsLenAtDash() > 0 {
				execArgs = args[cmd.ArgsLenAtDash():]
			}

			conn, err := dial(addr)
			if err != nil {
				return fmt.Errorf("connect: %w", err)
			}
			defer conn.Close()

			envMap := make(map[string]string)
			for _, e := range envVars {
				parts := strings.SplitN(e, "=", 2)
				if len(parts) == 2 {
					envMap[parts[0]] = parts[1]
				}
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), grpcTimeout)
			defer cancel()

			client := pb.NewAgentServiceClient(conn)
			resp, err := client.Execute(ctx, &pb.ExecuteRequest{
				Args:           execArgs,
				Env:            envMap,
				TimeoutSeconds: timeoutSeconds,
			})
			if err != nil {
				return fmt.Errorf("execute: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Started process with PID %d\n", resp.GetPid())
			return nil
		},
	}

	cmd.Flags().Int32Var(&timeoutSeconds, "timeout-seconds", 0, "process timeout in seconds (0 = no timeout)")
	cmd.Flags().StringArrayVar(&envVars, "env", nil, "environment variables (K=V)")

	return cmd
}
