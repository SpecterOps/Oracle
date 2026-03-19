package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "github.com/labkit/labkit/gen/labkit/v1"
	"github.com/labkit/labkit/internal/agent"
	"google.golang.org/grpc"
)

var (
	version = "dev"
)

func main() {
	listen := flag.String("listen", "0.0.0.0:9090", "address to listen on")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("labagent", version)
		os.Exit(0)
	}

	storage, err := agent.NewStorage()
	if err != nil {
		log.Fatalf("Failed to create storage: %v", err)
	}

	srv := grpc.NewServer()
	agentServer := agent.NewServer(storage)
	pb.RegisterAgentServiceServer(srv, agentServer)

	lis, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", *listen, err)
	}

	// Graceful shutdown on SIGINT/SIGTERM.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("Received %s, shutting down...", sig)
		srv.GracefulStop()
		if err := storage.Cleanup(); err != nil {
			log.Printf("Cleanup error: %v", err)
		}
	}()

	log.Printf("labagent %s listening on %s", version, *listen)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
