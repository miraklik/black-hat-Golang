package main

import (
	"c2/api/proto/api"
	"context"
	"fmt"
	"log"
	"os"

	"google.golang.org/grpc"
)

func main() {
	var (
		opts   []grpc.DialOption
		conn   *grpc.ClientConn
		err    error
		client api.AdminClient
	)

	opts = append(opts, grpc.WithInsecure())
	if conn, err = grpc.NewClient(fmt.Sprintf("localhost:%d", 5555), opts...); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()
	client = api.NewAdminClient(conn)
	cmd := new(api.Command)
	cmd.In = os.Args[1]
	ctx := context.Background()
	cmd, err = client.RunCommand(ctx, cmd)
	if err != nil {
		log.Fatalf("Failed to fetch command: %v", err)
	}

	fmt.Printf("Output: %s\n", cmd.Out)
}
