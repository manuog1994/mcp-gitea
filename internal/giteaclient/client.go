// Package giteaclient constructs the single Gitea SDK client used by the server.
//
// The client is built exactly once in main from a resolved config.Config and is
// injected into tool packages by dependency injection. There are no package-
// level globals holding the client or the token.
package giteaclient

import (
	"code.gitea.io/sdk/gitea"

	"github.com/manuog1994/mcp-gitea/internal/config"
)

// New constructs a Gitea API client configured for the URL and token in cfg.
//
// The URL is passed positionally (the SDK's NewClient takes it as its first
// argument) and the token is applied via SetToken, which the SDK sends as an
// "Authorization: token <token>" header on every request.
//
// SetGiteaVersion("") tells the SDK to skip its startup version probe, so
// construction is deterministic and does not require the server to be reachable
// yet — reachability is exercised when a tool actually calls the API.
func New(cfg config.Config) (*gitea.Client, error) {
	return gitea.NewClient(
		cfg.URL,
		gitea.SetToken(cfg.Token),
		gitea.SetGiteaVersion(""),
	)
}
