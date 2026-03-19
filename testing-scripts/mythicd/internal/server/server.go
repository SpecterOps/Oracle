package server

import (
	"fmt"
	"log"
	"net"

	pb "mythicd/gen/mythicd/v1"
	"mythicd/internal/config"

	"google.golang.org/grpc"
)

func Run(cfg config.ServerConfig) error {
	lis, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return fmt.Errorf("listen %s: %w", cfg.Listen, err)
	}

	srv := grpc.NewServer()
	pb.RegisterMythicDaemonServer(srv, NewHandler(cfg))

	log.Printf("mythicd-server %s listening on %s", version, cfg.Listen)
	log.Printf("  mythic-cli: %s", cfg.MythicCLI)
	log.Printf("  mythic-dir: %s", cfg.MythicDir)
	log.Printf("  staging-dir: %s", cfg.StagingDir)

	return srv.Serve(lis)
}
