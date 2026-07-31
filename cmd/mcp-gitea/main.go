// Command mcp-gitea runs the MCP server that exposes the Gitea REST API as
// MCP tools over stdio.
//
// Wiring: config.Load (from env, fail-fast) -> giteaclient.New (one client) ->
// server.New (MCP server) -> server.Run over a stdio transport. The process
// exits cleanly on SIGINT / context cancellation.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"

	"github.com/manuog1994/mcp-gitea/internal/config"
	"github.com/manuog1994/mcp-gitea/internal/giteaclient"
	"github.com/manuog1994/mcp-gitea/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration error", "error", err)
		os.Exit(1)
	}
	slog.Info("starting mcp-gitea", "config", cfg)

	client, err := giteaclient.New(cfg)
	if err != nil {
		slog.Error("gitea client error", "error", err)
		os.Exit(1)
	}

	srv := server.New(client)

	// Honor SIGINT so the stdio server shuts down cleanly when the host drops
	// the connection or the user interrupts the process.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// A SIGINT cancels ctx; Run then returns context.Canceled, which is an
	// intentional shutdown rather than a failure, so it must exit cleanly.
	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}
