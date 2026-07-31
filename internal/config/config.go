// Package config loads runtime configuration from the process environment.
//
// The mcp-gitea server requires two environment variables to start:
//   - GITEA_URL:   the base URL of the Gitea instance
//   - GITEA_TOKEN: the access token used to authenticate against the API
//
// Load fails fast with a human-readable error naming the missing variable.
// The token is never logged: Config.String redacts it.
package config

import (
	"fmt"
	"os"
)

// Config holds the resolved runtime configuration.
type Config struct {
	URL   string
	Token string
}

// Load reads GITEA_URL and GITEA_TOKEN from the environment. It returns an
// error naming the first missing or empty required variable, so startup can
// surface an actionable message instead of a silent placeholder default.
func Load() (Config, error) {
	url := os.Getenv("GITEA_URL")
	if url == "" {
		return Config{}, fmt.Errorf("GITEA_URL is required but was not set")
	}

	token := os.Getenv("GITEA_TOKEN")
	if token == "" {
		return Config{}, fmt.Errorf("GITEA_TOKEN is required but was not set")
	}

	return Config{URL: url, Token: token}, nil
}

// String returns a human-readable representation of the configuration with the
// token redacted. It is safe to use in logs and error messages.
func (c Config) String() string {
	return fmt.Sprintf("URL=%s Token=<redacted>", c.URL)
}
