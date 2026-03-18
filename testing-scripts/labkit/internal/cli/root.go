package cli

import (
	"time"

	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var grpcTimeout time.Duration

func NewRootCmd(version string) *cobra.Command {
	root := &cobra.Command{
		Use:     "labctl",
		Short:   "LabKit CLI — control remote lab agents",
		Version: version,
	}

	root.PersistentFlags().DurationVar(&grpcTimeout, "timeout", 30*time.Second, "gRPC call deadline")

	root.AddCommand(
		newUploadCmd(),
		newExecCmd(),
		newKillCmd(),
		newStatusCmd(),
		newResetCmd(),
	)

	return root
}

func dial(addr string) (*grpc.ClientConn, error) {
	return grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
}
