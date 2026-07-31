package giteaclient_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/manuog1994/mcp-gitea/internal/config"
	"github.com/manuog1994/mcp-gitea/internal/giteaclient"
)

// newProbeServer returns a test server that records the Authorization header
// and marks whether it was hit, replying with a minimal valid user JSON so any
// client method relying on /api/v1/user succeeds.
func newProbeServer(t *testing.T, token string) (*httptest.Server, func() (bool, string)) {
	t.Helper()
	var hit bool
	var gotAuth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"login":"probe"}`))
	}))
	return ts, func() (bool, string) { return hit, gotAuth }
}

func TestNew_BuildsClientHittingConfiguredURLWithToken(t *testing.T) {
	for _, token := range []string{"token-one", "a-different-token"} {
		t.Run(token, func(t *testing.T) {
			ts, probe := newProbeServer(t, token)
			defer ts.Close()

			cfg := config.Config{URL: ts.URL, Token: token}
			client, err := giteaclient.New(cfg)
			if err != nil {
				t.Fatalf("New returned an error: %v", err)
			}
			if client == nil {
				t.Fatal("New returned a nil client")
			}

			// Trigger an authenticated request through the constructed client.
			if _, _, err := client.GetMyUserInfo(); err != nil {
				t.Fatalf("GetMyUserInfo failed: %v", err)
			}

			hit, gotAuth := probe()
			if !hit {
				t.Error("expected the request to reach the configured URL, but the test server was never hit")
			}
			if want := "token " + token; gotAuth != want {
				t.Errorf("Authorization header: got %q, want %q", gotAuth, want)
			}
		})
	}
}
