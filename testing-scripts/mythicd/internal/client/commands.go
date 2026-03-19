package client

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	pb "mythicd/gen/mythicd/v1"
	"mythicd/internal/config"

	"github.com/spf13/cobra"
)

func BuildRootCmd() *cobra.Command {
	cfg := config.DefaultClientConfig()

	root := &cobra.Command{
		Use:   "mythicd-cli",
		Short: "Mythic agent deployment tool",
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVarP(&cfg.Server, "server", "s", cfg.Server, "daemon address (env: MYTHICD_SERVER)")
	root.PersistentFlags().IntVarP(&cfg.Timeout, "timeout", "t", cfg.Timeout, "timeout in seconds")

	dial := func() (*Client, context.Context, context.CancelFunc, error) {
		c, err := Connect(cfg.Server)
		if err != nil {
			return nil, nil, nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Timeout)*time.Second)
		return c, ctx, cancel, nil
	}

	root.AddCommand(pingCmd(dial))
	root.AddCommand(uploadCmd(dial))
	root.AddCommand(execCmd(dial, "install", pb.Operation_OPERATION_INSTALL))
	root.AddCommand(execCmd(dial, "build", pb.Operation_OPERATION_BUILD))
	root.AddCommand(execCmd(dial, "start", pb.Operation_OPERATION_START))
	root.AddCommand(execCmd(dial, "stop", pb.Operation_OPERATION_STOP))
	root.AddCommand(execCmd(dial, "restart", pb.Operation_OPERATION_RESTART))
	root.AddCommand(statusCmd(dial))
	root.AddCommand(logsCmd(dial))
	root.AddCommand(deployCmd(dial))

	return root
}

type dialFunc func() (*Client, context.Context, context.CancelFunc, error)

func pingCmd(dial dialFunc) *cobra.Command {
	return &cobra.Command{
		Use:   "ping",
		Short: "Health check the daemon",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			c, ctx, cancel, err := dial()
			if err != nil {
				return err
			}
			defer cancel()
			defer c.Close()

			resp, err := c.Daemon().Ping(ctx, &pb.PingRequest{})
			if err != nil {
				return fmt.Errorf("ping failed: %w", err)
			}
			fmt.Printf("mythicd-server %s\n", resp.Version)
			fmt.Printf("  mythic-cli: %s\n", resp.MythicCliPath)
			fmt.Printf("  mythic-dir: %s\n", resp.MythicDir)
			return nil
		},
	}
}

func uploadCmd(dial dialFunc) *cobra.Command {
	var agentName string
	cmd := &cobra.Command{
		Use:   "upload <local-path>",
		Short: "Upload agent source to the daemon",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, ctx, cancel, err := dial()
			if err != nil {
				return err
			}
			defer cancel()
			defer c.Close()

			resp, err := UploadAgent(ctx, c.Daemon(), args[0], agentName)
			if err != nil {
				return err
			}
			fmt.Printf("Uploaded to %s (%d bytes received)\n", resp.ExtractPath, resp.BytesReceived)
			return nil
		},
	}
	cmd.Flags().StringVar(&agentName, "agent", "", "agent name (required)")
	cmd.MarkFlagRequired("agent")
	return cmd
}

func execCmd(dial dialFunc, name string, op pb.Operation) *cobra.Command {
	return &cobra.Command{
		Use:   fmt.Sprintf("%s <agent-name>", name),
		Short: fmt.Sprintf("Run mythic-cli %s for an agent", name),
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, ctx, cancel, err := dial()
			if err != nil {
				return err
			}
			defer cancel()
			defer c.Close()

			stream, err := c.Daemon().Exec(ctx, &pb.ExecRequest{
				Operation: op,
				AgentName: args[0],
			})
			if err != nil {
				return err
			}

			exitCode, err := PrintExecStream(stream)
			if err != nil {
				return err
			}
			if exitCode != 0 {
				os.Exit(exitCode)
			}
			return nil
		},
	}
}

func statusCmd(dial dialFunc) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show container status",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			c, ctx, cancel, err := dial()
			if err != nil {
				return err
			}
			defer cancel()
			defer c.Close()

			resp, err := c.Daemon().Status(ctx, &pb.StatusRequest{})
			if err != nil {
				return err
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tSTATUS\tIMAGE\tPORTS")
			for _, c := range resp.Containers {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", c.Name, c.Status, c.Image, c.Ports)
			}
			return w.Flush()
		},
	}
}

func logsCmd(dial dialFunc) *cobra.Command {
	var tail int32
	var follow bool
	cmd := &cobra.Command{
		Use:   "logs <agent-name>",
		Short: "Show container logs",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, ctx, cancel, err := dial()
			if err != nil {
				return err
			}
			defer cancel()
			defer c.Close()

			stream, err := c.Daemon().Logs(ctx, &pb.LogsRequest{
				AgentName: args[0],
				Tail:      tail,
				Follow:    follow,
			})
			if err != nil {
				return err
			}

			exitCode, err := PrintExecStream(stream)
			if err != nil {
				return err
			}
			if exitCode != 0 {
				os.Exit(exitCode)
			}
			return nil
		},
	}
	cmd.Flags().Int32VarP(&tail, "tail", "n", 0, "number of lines to show from end")
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "follow log output")
	return cmd
}

func deployCmd(dial dialFunc) *cobra.Command {
	var agentName string
	cmd := &cobra.Command{
		Use:   "deploy <local-path>",
		Short: "Full workflow: upload + install + build + start",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, ctx, cancel, err := dial()
			if err != nil {
				return err
			}
			defer cancel()
			defer c.Close()

			return StreamDeploy(ctx, c.Daemon(), args[0], agentName)
		},
	}
	cmd.Flags().StringVar(&agentName, "agent", "", "agent name (required)")
	cmd.MarkFlagRequired("agent")
	return cmd
}
