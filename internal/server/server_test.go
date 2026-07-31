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

// TestNew_RegistersRepoTools proves the repository tools are actually
// registered and discoverable over the MCP protocol: it connects a real client
// to the server over an in-memory transport and lists tools. This is the
// end-to-end evidence that server.New wires repos.Register and each tool's
// schema infers without panicking.
func TestNew_RegistersRepoTools(t *testing.T) {
	s := server.New(mustClient(t))

	serverT, clientT := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- s.Run(ctx, serverT) }()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1"}, nil)
	session, err := client.Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	defer func() { _ = session.Close() }()

	res, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}

	want := map[string]bool{
		"list_my_repos":   false,
		"get_repo":        false,
		"list_user_repos": false,
		"create_repo":     false,
		"delete_repo":     false,
	}
	for _, tool := range res.Tools {
		if _, ok := want[tool.Name]; ok {
			want[tool.Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("expected tool %q to be registered, but it was missing", name)
		}
	}
	if t.Failed() {
		t.Logf("registered tools: %v", toolNames(res.Tools))
	}
}

func toolNames(tools []*mcp.Tool) []string {
	names := make([]string, len(tools))
	for i, tool := range tools {
		names[i] = tool.Name
	}
	return names
}
