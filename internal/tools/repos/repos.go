// Package repos implements the repository tools exposed by the mcp-gitea
// server.
//
// Each tool follows the pipeline contract: parse typed input -> call the
// injected Gitea client -> map any failure through errors.ToMCPError -> return
// a typed Output whose JSON schema is auto-inferred from Go struct tags by the
// MCP SDK's AddTool.
//
// Tools holds the injected *gitea.Client built once in main and shared by every
// handler. Register wires every tool into the MCP server through the generic
// mcp.AddTool; server.New calls Register so the tool set grows with the package.
package repos

import (
	"context"
	"fmt"
	"strings"
	"time"

	"code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/manuog1994/mcp-gitea/internal/errors"
	"github.com/manuog1994/mcp-gitea/internal/shared"
)

// Tools groups the repository tool handlers around a single injected Gitea
// client. The zero value is not usable; construct one with New.
type Tools struct {
	client *gitea.Client
}

// New returns a Tools value backed by client. The client is the only state a
// handler needs, so all repository tools share one Tools instance.
func New(client *gitea.Client) *Tools {
	return &Tools{client: client}
}

// Register installs every repository tool on s. It is called by server.New so
// adding a tool here makes it immediately available without touching callers.
func (t *Tools) Register(s *mcp.Server) {
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "list_my_repos",
			Description: "List repositories owned by or accessible to the authenticated user, paginated.",
		},
		t.ListMyRepos,
	)
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "get_repo",
			Description: "Fetch a single repository by its owner login and name.",
		},
		t.GetRepo,
	)
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "list_user_repos",
			Description: "List a user's public (and token-visible) repositories, paginated, by username.",
		},
		t.ListUserRepos,
	)
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "create_repo",
			Description: "Create a repository owned by the authenticated user. Requires a write-scoped token.",
		},
		t.CreateRepo,
	)
	mcp.AddTool(s,
		&mcp.Tool{
			Name:        "delete_repo",
			Description: "Delete a repository by its owner login and name. Requires a delete-scoped token.",
		},
		t.DeleteRepo,
	)
}

// ListMyReposIn is the input for list_my_repos. Pagination is optional: omitted
// (zero) values are normalized to page=1, page_size=30 by shared.Defaults.
type ListMyReposIn struct {
	shared.Pagination
}

// ListMyReposOut is the typed output for list_my_repos: a page of repositories
// the authenticated user can see.
type ListMyReposOut struct {
	Repos []Repo `json:"repos" jsonschema:"Repositories accessible to the authenticated user on this page"`
}

// ListMyRepos lists the authenticated user's repositories. It normalizes
// pagination defaults before calling the Gitea SDK and maps any API failure to
// an IsError MCP result instead of returning a hard error.
func (t *Tools) ListMyRepos(_ context.Context, _ *mcp.CallToolRequest, in ListMyReposIn) (*mcp.CallToolResult, ListMyReposOut, error) {
	pg := in.Pagination.Defaults()
	repos, resp, err := t.client.ListMyRepos(gitea.ListReposOptions{
		ListOptions: gitea.ListOptions{Page: pg.Page, PageSize: pg.PageSize},
	})
	if err != nil || resp == nil || resp.StatusCode >= 400 {
		return errors.ToMCPError(resp, err), ListMyReposOut{}, nil
	}
	return nil, ListMyReposOut{Repos: toRepos(repos)}, nil
}

// GetRepoIn is the input for get_repo: the owner and repo identify exactly one
// repository. Both fields are required (no omitempty).
type GetRepoIn struct {
	shared.OwnerRepo
}

// GetRepoOut is the typed output for get_repo: a single repository.
type GetRepoOut struct {
	Repo Repo `json:"repo" jsonschema:"The requested repository"`
}

// GetRepo fetches a single repository by owner and name. Any API failure (most
// commonly 404 for a missing repo) is mapped to an IsError MCP result.
func (t *Tools) GetRepo(_ context.Context, _ *mcp.CallToolRequest, in GetRepoIn) (*mcp.CallToolResult, GetRepoOut, error) {
	r, resp, err := t.client.GetRepo(in.Owner, in.Repo)
	if err != nil || resp == nil || resp.StatusCode >= 400 {
		return errors.ToMCPError(resp, err), GetRepoOut{}, nil
	}
	return nil, GetRepoOut{Repo: toRepo(r)}, nil
}

// ListUserReposIn is the input for list_user_repos: a required username plus
// optional pagination (Defaults: page=1, page_size=30).
type ListUserReposIn struct {
	Username string `json:"username" jsonschema:"User login whose repositories to list"`
	shared.Pagination
}

// ListUserReposOut is the typed output for list_user_repos: a page of the
// user's repositories.
type ListUserReposOut struct {
	Repos []Repo `json:"repos" jsonschema:"The user's repositories on this page"`
}

// ListUserRepos lists a user's repositories by username. It normalizes
// pagination defaults before calling the Gitea SDK and maps any API failure
// (e.g. 404 for an unknown user) to an IsError MCP result.
func (t *Tools) ListUserRepos(_ context.Context, _ *mcp.CallToolRequest, in ListUserReposIn) (*mcp.CallToolResult, ListUserReposOut, error) {
	pg := in.Pagination.Defaults()
	repos, resp, err := t.client.ListUserRepos(in.Username, gitea.ListReposOptions{
		ListOptions: gitea.ListOptions{Page: pg.Page, PageSize: pg.PageSize},
	})
	if err != nil || resp == nil || resp.StatusCode >= 400 {
		return errors.ToMCPError(resp, err), ListUserReposOut{}, nil
	}
	return nil, ListUserReposOut{Repos: toRepos(repos)}, nil
}

// CreateRepoIn is the input for create_repo. Name is required (no omitempty, so
// the SDK infers it as a required schema field); all other creation fields are
// optional and map onto gitea.CreateRepoOption. The repository is created under
// the authenticated user (POST /user/repos), matching the v1 write scope.
type CreateRepoIn struct {
	Name          string `json:"name" jsonschema:"Repository name (required)"`
	Description   string `json:"description,omitempty" jsonschema:"Repository description"`
	Private       bool   `json:"private,omitempty" jsonschema:"Whether the repository is private"`
	AutoInit      bool   `json:"auto_init,omitempty" jsonschema:"Whether to auto-initialize the repository with an initial commit"`
	DefaultBranch string `json:"default_branch,omitempty" jsonschema:"Default branch name (used when auto-initializing)"`
	Gitignores    string `json:"gitignores,omitempty" jsonschema:"Comma-separated gitignore template(s) to apply"`
	License       string `json:"license,omitempty" jsonschema:"License template to apply"`
	Readme        string `json:"readme,omitempty" jsonschema:"Readme template to apply"`
	IssueLabels   string `json:"issue_labels,omitempty" jsonschema:"Issue label set to use"`
}

// CreateRepoOut is the typed output for create_repo: the created repository,
// projected through the flat Repo DTO (gitea.Repository is self-referential and
// cannot be used directly as a tool output).
type CreateRepoOut struct {
	Repo Repo `json:"repo" jsonschema:"The created repository"`
}

// CreateRepo creates a repository owned by the authenticated user. It validates
// the required name locally before calling the SDK: the Gitea SDK's own
// CreateRepoOption.Validate returns (nil, nil, err) for an empty name, and a nil
// response would otherwise map to "unable to reach Gitea" rather than a
// validation failure. Any API failure is mapped to an IsError MCP result.
func (t *Tools) CreateRepo(_ context.Context, _ *mcp.CallToolRequest, in CreateRepoIn) (*mcp.CallToolResult, CreateRepoOut, error) {
	if strings.TrimSpace(in.Name) == "" {
		res := &mcp.CallToolResult{}
		res.SetError(fmt.Errorf("validation error (422): name is required"))
		return res, CreateRepoOut{}, nil
	}
	r, resp, err := t.client.CreateRepo(gitea.CreateRepoOption{
		Name:          in.Name,
		Description:   in.Description,
		Private:       in.Private,
		AutoInit:      in.AutoInit,
		DefaultBranch: in.DefaultBranch,
		Gitignores:    in.Gitignores,
		License:       in.License,
		Readme:        in.Readme,
		IssueLabels:   in.IssueLabels,
	})
	if err != nil || resp == nil || resp.StatusCode >= 400 {
		return errors.ToMCPError(resp, err), CreateRepoOut{}, nil
	}
	return nil, CreateRepoOut{Repo: toRepo(r)}, nil
}

// DeleteRepoIn is the input for delete_repo: the owner and repo identify exactly
// one repository. Both fields are required (no omitempty).
type DeleteRepoIn struct {
	shared.OwnerRepo
}

// DeleteRepoOut is the typed output for delete_repo: a success confirmation.
// Gitea returns no body on a successful delete (204), so the tool echoes the
// owner/repo it acted on and a Deleted flag rather than a payload.
type DeleteRepoOut struct {
	Deleted bool   `json:"deleted" jsonschema:"Whether the repository was deleted"`
	Owner   string `json:"owner" jsonschema:"Owner of the deleted repository"`
	Repo    string `json:"repo" jsonschema:"Name of the deleted repository"`
}

// DeleteRepo deletes a repository by owner and name. Any API failure (most
// commonly 403 for a token lacking the delete scope) is mapped to an IsError MCP
// result; success returns a confirmation echoing the targeted owner/repo.
func (t *Tools) DeleteRepo(_ context.Context, _ *mcp.CallToolRequest, in DeleteRepoIn) (*mcp.CallToolResult, DeleteRepoOut, error) {
	resp, err := t.client.DeleteRepo(in.Owner, in.Repo)
	if err != nil || resp == nil || resp.StatusCode >= 400 {
		return errors.ToMCPError(resp, err), DeleteRepoOut{}, nil
	}
	return nil, DeleteRepoOut{Deleted: true, Owner: in.Owner, Repo: in.Repo}, nil
}

// Repo is the minimal, flat projection of a Gitea repository returned by the
// read tools. It intentionally avoids gitea.Repository's self-referential fields
// (e.g. Parent *Repository), which the SDK's jsonschema inference cannot cycle
// over, and exposes only the fields useful to an AI consumer.
type Repo struct {
	ID            int64     `json:"id"             jsonschema:"Unique repository identifier"`
	Name          string    `json:"name"           jsonschema:"Repository name"`
	FullName      string    `json:"full_name"      jsonschema:"Owner-prefixed full name"`
	Description   string    `json:"description"    jsonschema:"Repository description"`
	Private       bool      `json:"private"        jsonschema:"Whether the repository is private"`
	Fork          bool      `json:"fork"           jsonschema:"Whether this repository is a fork"`
	Archived      bool      `json:"archived"       jsonschema:"Whether the repository is archived"`
	HTMLURL       string    `json:"html_url"       jsonschema:"Web URL of the repository"`
	DefaultBranch string    `json:"default_branch" jsonschema:"Default branch name"`
	Language      string    `json:"language"       jsonschema:"Primary language"`
	Stars         int       `json:"stars"          jsonschema:"Star count"`
	Forks         int       `json:"forks"          jsonschema:"Fork count"`
	OpenIssues    int       `json:"open_issues"    jsonschema:"Open issue count"`
	Created       time.Time `json:"created_at"     jsonschema:"Creation timestamp"`
	Updated       time.Time `json:"updated_at"     jsonschema:"Last-update timestamp"`
}

// toRepo maps a Gitea repository to the flat Repo projection. A nil input
// yields the zero Repo.
func toRepo(r *gitea.Repository) Repo {
	if r == nil {
		return Repo{}
	}
	return Repo{
		ID:            r.ID,
		Name:          r.Name,
		FullName:      r.FullName,
		Description:   r.Description,
		Private:       r.Private,
		Fork:          r.Fork,
		Archived:      r.Archived,
		HTMLURL:       r.HTMLURL,
		DefaultBranch: r.DefaultBranch,
		Language:      r.Language,
		Stars:         r.Stars,
		Forks:         r.Forks,
		OpenIssues:    r.OpenIssues,
		Created:       r.Created,
		Updated:       r.Updated,
	}
}

// toRepos maps a slice of Gitea repositories to the flat Repo projection.
func toRepos(rs []*gitea.Repository) []Repo {
	out := make([]Repo, len(rs))
	for i, r := range rs {
		out[i] = toRepo(r)
	}
	return out
}
