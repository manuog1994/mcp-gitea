// Package server owns the MCP server lifecycle and the tool-registration seam.
//
// server.New builds an mcp.Server identified as "mcp-gitea" and stores the
// injected Gitea client. Slice 1 registers zero tools: the server compiles and
// serves an empty tool set. Tool domains (e.g. internal/tools/repos) register
// handlers later through MCPServer and the injected client, without touching
// this constructor again.
package server

import (
	"context"

	"code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/manuog1994/mcp-gitea/internal/tools/repos"
)

const (
	serverName    = "mcp-gitea"
	serverVersion = "0.1.0"
)

// Server wraps the MCP server and the injected Gitea client.
type Server struct {
	srv    *mcp.Server
	client *gitea.Client
}

// New constructs the MCP server. It accepts the Gitea client and registers the
// available tool domains against it (currently repositories). Additional
// domains register themselves inside their own Register method.
func New(client *gitea.Client) *Server {
	srv := mcp.NewServer(
		&mcp.Implementation{Name: serverName, Version: serverVersion},
		nil,
	)
	repos.New(client).Register(srv)
	return &Server{srv: srv, client: client}
}

// MCPServer exposes the underlying *mcp.Server. Tool domains use it to register
// handlers incrementally (mcp.AddTool) without re-architecting New.
func (s *Server) MCPServer() *mcp.Server { return s.srv }

// Client exposes the injected Gitea client for tool domains to consume.
func (s *Server) Client() *gitea.Client { return s.client }

// Run serves the MCP protocol over the given transport until ctx is cancelled,
// then returns. Production wires StdioTransport; tests may inject an
// in-memory transport.
func (s *Server) Run(ctx context.Context, t mcp.Transport) error {
	return s.srv.Run(ctx, t)
}
