package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/manuog1994/mcp-gitea/internal/config"
	"github.com/manuog1994/mcp-gitea/internal/giteaclient"
	"github.com/manuog1994/mcp-gitea/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"code.gitea.io/sdk/gitea"
)

// mustClient builds a real Gitea client without touching the network
// (SetGiteaVersion skips the startup probe), suitable for wiring into a server.
func mustClient(t *testing.T) *gitea.Client {
	t.Helper()
	c, err := giteaclient.New(config.Config{URL: "http://localhost:9999", Token: "t"})
	if err != nil {
		t.Fatalf("giteaclient.New: %v", err)
	}
	return c
}

func TestNew_BuildsServer(t *testing.T) {
	s := server.New(mustClient(t))
	if s == nil {
		t.Fatal("New returned a nil server")
	}
	if s.MCPServer() == nil {
		t.Error("expected the underlying *mcp.Server to be exposed for tool registration")
	}
}

func TestRun_ReturnsWhenContextCancelled(t *testing.T) {
	s := server.New(mustClient(t))

	// An in-memory transport keeps the test off real stdin/stdout while still
	// exercising the real Run lifecycle.
	transport, _ := mcp.NewInMemoryTransports()

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- s.Run(ctx, transport) }()

	cancel()

	select {
	case <-errCh:
		// Run returned (with or without a context error) and did not crash.
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after context cancellation")
	}
}
