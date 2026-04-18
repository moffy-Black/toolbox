package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/kurokawa/devtoolbox-mcp/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var version = "dev"

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	s := server.New(version)
	if err := s.Run(ctx, mcp.NewStdioTransport()); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
