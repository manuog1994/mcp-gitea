package repos_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/manuog1994/mcp-gitea/internal/config"
	"github.com/manuog1994/mcp-gitea/internal/giteaclient"
	"github.com/manuog1994/mcp-gitea/internal/tools/repos"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// testClient builds a Gitea SDK client whose requests are served by ts. It
// reuses the production giteaclient.New constructor so the tool under test
// exercises the same wiring (base URL + token header) as main.
func testClient(t *testing.T, ts *httptest.Server) *repos.Tools {
	t.Helper()
	client, err := giteaclient.New(config.Config{URL: ts.URL, Token: "test-token"})
	if err != nil {
		t.Fatalf("giteaclient.New: %v", err)
	}
	return repos.New(client)
}

// resultText joins the TextContent of a CallToolResult, failing if empty.
func resultText(t *testing.T, r *mcp.CallToolResult) string {
	t.Helper()
	var out string
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			out += tc.Text
		}
	}
	if out == "" {
		t.Fatalf("expected non-empty text content, got %v", r.Content)
	}
	return out
}

func TestListMyRepos_DefaultsAndReturnsPage(t *testing.T) {
	var gotQuery url.Values
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":1,"name":"my-repo","full_name":"owner/my-repo"}]`))
	}))
	defer ts.Close()

	tools := testClient(t, ts)
	// Empty pagination: Defaults() must normalize to page=1, page_size=30.
	res, out, err := tools.ListMyRepos(context.Background(), &mcp.CallToolRequest{}, repos.ListMyReposIn{})
	if err != nil {
		t.Fatalf("unexpected hard error: %v", err)
	}
	if res != nil {
		t.Errorf("success should return a nil result (auto-filled from out), got %+v", res)
	}
	if len(out.Repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(out.Repos))
	}
	if out.Repos[0].Name != "my-repo" {
		t.Errorf("repo name: got %q, want %q", out.Repos[0].Name, "my-repo")
	}
	// Defaults(): page_size 0 -> 30, sent as Gitea's "limit" query param.
	if got, want := gotQuery.Get("limit"), "30"; got != want {
		t.Errorf("limit query: got %q, want %q", got, want)
	}
	if got, want := gotQuery.Get("page"), "1"; got != want {
		t.Errorf("page query: got %q, want %q", got, want)
	}
}

func TestListMyRepos_UnauthorizedSurfacesError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"bad token"}`))
	}))
	defer ts.Close()

	tools := testClient(t, ts)
	res, out, err := tools.ListMyRepos(context.Background(), &mcp.CallToolRequest{}, repos.ListMyReposIn{})
	if err != nil {
		t.Fatalf("API errors must not be hard errors, got: %v", err)
	}
	if res == nil || !res.IsError {
		t.Fatal("expected an IsError result for 401, got nil or non-error result")
	}
	if !strings.Contains(resultText(t, res), "unauthorized") {
		t.Errorf("error message should mention unauthorized, got %q", resultText(t, res))
	}
	if len(out.Repos) != 0 {
		t.Errorf("error path should return empty repos, got %d", len(out.Repos))
	}
}
