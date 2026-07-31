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
	"github.com/manuog1994/mcp-gitea/internal/shared"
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

func TestGetRepo_ReturnsSingleRepository(t *testing.T) {
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":5,"name":"the-repo","full_name":"owner/the-repo","description":"a repo"}`))
	}))
	defer ts.Close()

	tools := testClient(t, ts)
	res, out, err := tools.GetRepo(context.Background(), &mcp.CallToolRequest{}, repos.GetRepoIn{
		OwnerRepo: shared.OwnerRepo{Owner: "owner", Repo: "the-repo"},
	})
	if err != nil {
		t.Fatalf("unexpected hard error: %v", err)
	}
	if res != nil {
		t.Errorf("success should return a nil result, got %+v", res)
	}
	if out.Repo.Name != "the-repo" {
		t.Errorf("repo name: got %q, want %q", out.Repo.Name, "the-repo")
	}
	if out.Repo.FullName != "owner/the-repo" {
		t.Errorf("full name: got %q, want %q", out.Repo.FullName, "owner/the-repo")
	}
	if want := "/api/v1/repos/owner/the-repo"; !strings.HasPrefix(gotPath, want) {
		t.Errorf("request path: got %q, want prefix %q", gotPath, want)
	}
}

func TestGetRepo_MissingRepoSurfacesNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"not found"}`))
	}))
	defer ts.Close()

	tools := testClient(t, ts)
	res, out, err := tools.GetRepo(context.Background(), &mcp.CallToolRequest{}, repos.GetRepoIn{
		OwnerRepo: shared.OwnerRepo{Owner: "owner", Repo: "missing"},
	})
	if err != nil {
		t.Fatalf("API errors must not be hard errors, got: %v", err)
	}
	if res == nil || !res.IsError {
		t.Fatal("expected an IsError result for 404, got nil or non-error result")
	}
	if !strings.Contains(resultText(t, res), "not found") {
		t.Errorf("error message should mention not found, got %q", resultText(t, res))
	}
	if out.Repo.Name != "" {
		t.Errorf("error path should return an empty repo, got %+v", out.Repo)
	}
}

func TestListUserRepos_ReturnsUserReposWithUsernameAndPagination(t *testing.T) {
	var gotPath string
	var gotQuery url.Values
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":7,"name":"user-repo","full_name":"alice/user-repo"}]`))
	}))
	defer ts.Close()

	tools := testClient(t, ts)
	// Username required; pagination omitted -> Defaults() applies page=1, size=30.
	res, out, err := tools.ListUserRepos(context.Background(), &mcp.CallToolRequest{}, repos.ListUserReposIn{
		Username: "alice",
	})
	if err != nil {
		t.Fatalf("unexpected hard error: %v", err)
	}
	if res != nil {
		t.Errorf("success should return a nil result, got %+v", res)
	}
	if len(out.Repos) != 1 || out.Repos[0].Name != "user-repo" {
		t.Fatalf("expected one repo 'user-repo', got %+v", out.Repos)
	}
	if want := "/api/v1/users/alice/repos"; !strings.HasPrefix(gotPath, want) {
		t.Errorf("request path: got %q, want prefix %q", gotPath, want)
	}
	if got, want := gotQuery.Get("limit"), "30"; got != want {
		t.Errorf("limit query: got %q, want %q", got, want)
	}
}

func TestListUserRepos_UnknownUserSurfacesNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"user not found"}`))
	}))
	defer ts.Close()

	tools := testClient(t, ts)
	res, out, err := tools.ListUserRepos(context.Background(), &mcp.CallToolRequest{}, repos.ListUserReposIn{
		Username: "ghost",
	})
	if err != nil {
		t.Fatalf("API errors must not be hard errors, got: %v", err)
	}
	if res == nil || !res.IsError {
		t.Fatal("expected an IsError result for 404, got nil or non-error result")
	}
	if !strings.Contains(resultText(t, res), "not found") {
		t.Errorf("error message should mention not found, got %q", resultText(t, res))
	}
	if len(out.Repos) != 0 {
		t.Errorf("error path should return empty repos, got %d", len(out.Repos))
	}
}
