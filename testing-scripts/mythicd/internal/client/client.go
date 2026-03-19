package client

import (
	"fmt"

	pb "mythicd/gen/mythicd/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn   *grpc.ClientConn
	daemon pb.MythicDaemonClient
}

func Connect(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("connect %s: %w", addr, err)
	}
	return &Client{
		conn:   conn,
		daemon: pb.NewMythicDaemonClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) Daemon() pb.MythicDaemonClient {
	return c.daemon
}
