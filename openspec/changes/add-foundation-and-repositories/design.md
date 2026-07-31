# Design: Foundation & Repositories Pilot

## Technical Approach

Layered build: `config` → `giteaclient` → `errors` + `shared` → `server` → `tools/repos`. A single `*gitea.Client` is constructed once in `main` and injected into tool handlers by constructor — no globals. Each handler parses a typed input struct, calls the SDK, maps any failure via a single `toMCPError` helper, and returns a typed Output whose JSON schema the MCP SDK auto-infers from struct tags. Maps directly to the proposal's Tier 0→Tier 1 approach and both specs.

### SDK pinning (resolved via Go proxy, 2026-07-31)

```go
require (
    github.com/modelcontextprotocol/go-sdk v1.7.0  // latest stable; generic typed tools
    code.gitea.io/sdk/gitea v0.25.1                // latest stable
)
```

> Exploration #6807 cited the OLD 3-return handler shape `func(ctx, *CallToolRequest, in)(...Output, error)`. **v1.7.0 uses the generic `ToolHandlerFor[In,Out]` form.** This design targets v1.7.0; the signature churn risk is mitigated by decoupling `toMCPError` (see Decision 1).

## Architecture Decisions

| # | Decision | Alternatives | Rationale |
|---|----------|--------------|-----------|
| 1 | `toMCPError` returns `*mcp.CallToolResult` (the type owning `SetError`) | Return `CallToolResultFor[Out]`; inline switch per handler | `CallToolResult` is the stable base type across SDK churn; handlers embed/return it regardless of the generic wrapper. One switch, version-agnostic. |
| 2 | Generic typed handler `func(ctx, *ServerRequest[*CallToolParamsFor[In]]) (*CallToolResultFor[Out], error)` | 3-return legacy form | Required by v1.7.0; auto-infers schema from `json`+`jsonschema` tags. |
| 3 | Shared types live in `internal/shared/` (foundation), NOT `tools/repos/` | Co-locate in repos (proposal's informal grouping) | Spec says repos *depends on* foundation-owned `OwnerRepo`/`Pagination`; foundation ownership lets future domains import without depending on repos. |
| 4 | Defaults applied in-handler before building `gitea.ListOptions` (page 0→1, page_size 0→30) | SDK-side defaults; pointer fields | JSON omits → int zero value 0; explicit normalize step is testable and Gitea-`Page`-vs-`*Page`-proof. |
| 5 | Constructor DI: `repos.New(*gitea.Client) *Service`; methods are handlers | Package-global client; func closures | Spec mandates no globals; struct holds client, methods bind to `AddTool`. |
| 6 | `Config.String()` redacts token; startup logs URL only | Log full config; avoid any Config logging | Token must never reach logs/errors. |

## Data Flow

```
env GITEA_URL, GITEA_TOKEN
   │  config.Load()  →  Config{URL,Token}        (String() redacts token)
   ▼
giteaclient.New(cfg) → *gitea.Client             (SetURL + SetToken, one instance)
   │
   ▼
server.New(client)   → *mcp.Server  +  repos.New(client) handlers  →  mcp.AddTool(...) ×5
   │
   ▼
server.Run(ctx, &mcp.Stdio{})        ← blocks; honors ctx cancellation
                  │ tool/call
                  ▼
   handler(In) → client.X() → (data, *gitea.Response, err)
        │ err or resp.StatusCode≥400 → toMCPError(resp,err) → CallToolResult{IsError:true}
        └─ ok                         → Out{...}
```
Imports flow one direction: `main → {config,giteaclient,server}`; `server → {tools/repos, errors}`; `tools/repos → {shared, errors, gitea}`. No back-edges.

## Interfaces / Contracts

### Handler contract (canonical) + `get_repo` example
```go
type GetRepoIn  struct { shared.OwnerRepo }
type GetRepoOut struct { Repo *gitea.Repository `json:"repo"` }

func (s *Service) GetRepo(ctx context.Context, req *mcp.ServerRequest[*mcp.CallToolParamsFor[GetRepoIn]],
) (*mcp.CallToolResultFor[GetRepoOut], error) {
    in := req.Params.Arguments
    repo, resp, err := s.client.GetRepo(in.Owner, in.Repo)
    if err != nil || resp.StatusCode >= 400 {
        return mcp.AsResult(toMCPError(resp, err)), nil   // IsError=true, model recovers
    }
    return mcp.AsResult(&mcp.CallToolResult{}), GetRepoOut{Repo: repo}, nil
}
```
Hard `error` (2nd return) is reserved for programmer/SDK bugs (nil client, misuse) — never for API statuses.

### `toMCPError` — signature + full switch
```go
func toMCPError(resp *gitea.Response, err error) *mcp.CallToolResult {
    r := &mcp.CallToolResult{}
    switch {
    case resp == nil || err != nil:           // transport / unreachable
        r.SetError(fmt.Errorf("unable to reach Gitea: %w", err))
    default:
        switch resp.StatusCode {
        case 401: r.SetError(errors.New("unauthorized: check GITEA_TOKEN"))
        case 403: r.SetError(errors.New("forbidden: token lacks the required scope"))
        case 404: r.SetError(errors.New("not found"))
        case 409: r.SetError(errors.New("conflict: resource already exists"))
        case 422: r.SetError(errors.New("validation error (422)"))
        default:
            if resp.StatusCode >= 500 {
                r.SetError(fmt.Errorf("Gitea server error (%d)", resp.StatusCode))
            } else {
                r.SetError(fmt.Errorf("unexpected Gitea status (%d)", resp.StatusCode))
            }
        }
    }
    return r // IsError=true in every branch via SetError
}
```
`mcp.AsResult` (or field-embed) adapts the base result to `CallToolResultFor[Out]` per the pinned SDK — the one churn touchpoint, isolated here.

### Shared input types
```go
type OwnerRepo struct {
    Owner string `json:"owner" jsonschema:"description=Repository owner login"`
    Repo  string `json:"repo"  jsonschema:"description=Repository name"`
}
type Pagination struct {
    Page     int `json:"page,omitempty"      jsonschema:"description=1-based page (default 1)"`
    PageSize int `json:"page_size,omitempty" jsonschema:"description=Items per page (default 30)"`
}
func (p Pagination) Defaults() Pagination { if p.Page == 0 {p.Page=1}; if p.PageSize==0 {p.PageSize=30}; return p }
```

### Tool → Gitea SDK map (rules.design compliance)
| MCP tool | Gitea SDK method | Input | Scope |
|---|---|---|---|
| `list_my_repos` | `ListMyRepos(ListReposOptions)` | `Pagination` | read |
| `get_repo` | `GetRepo(owner, repo)` | `OwnerRepo` | read |
| `list_user_repos` | `ListUserRepos(user, ListReposOptions)` | `username`+`Pagination` | read |
| `create_repo` | `CreateRepo(CreateRepoOption)` | `name`+opts | write |
| `delete_repo` | `DeleteRepo(owner, repo)` | `OwnerRepo` | write/delete |

**Auth (rules.design)**: token read once from `GITEA_TOKEN`, injected via `gitea.SetToken`, reaches the SDK header only. Never stored in a global, never passed to `Errorf`/`slog`; `Config.String()` returns `URL=<url> Token=<redacted>`.

## File Changes

| File | Action | Description |
|------|--------|-------------|
| `cmd/mcp-gitea/main.go` | Create | wire config→client→server→`Run` |
| `internal/config/config.go` + `_test.go` | Create | env load, fail-fast naming var, redacting `String()` |
| `internal/giteaclient/client.go` + `_test.go` | Create | `New(Config) *gitea.Client` |
| `internal/errors/errors.go` + `_test.go` | Create | `toMCPError` switch (table test per code) |
| `internal/shared/types.go` + `_test.go` | Create | `OwnerRepo`, `Pagination`, `Defaults()` |
| `internal/server/server.go` + `_test.go` | Create | `mcp.NewServer`, `AddTool`×5, `Run` |
| `internal/tools/repos/repos.go` + `repos_test.go` | Create | 5 typed handlers |
| `go.mod` / `go.sum` | Modify | add both SDK deps |
| `README.md` | Modify | env setup + per-tool token scopes |

## Testing Strategy

| Layer | What | Approach |
|-------|------|----------|
| Unit | config fail-fast, `toMCPError` all codes, `Defaults()` | pure-func table tests |
| Integration | each repo tool | `httptest.Server` canned JSON → `gitea.NewClient(SetURL(ts.URL), SetToken, SetHTTPClient(ts.Client()))`; table per tool (200/401/403/404/422/5xx) |
| E2E | — | none (out of scope; no Gitea container) |

**Strict TDD order**: per tool — write `repos_test.go` case (RED) → handler (GREEN) → commit. Foundation first: `config`/`errors`/`client` tests before `server`/`repos`.

```go
ts := httptest.NewServer(http.HandlerFunc(func(w,r){ switch r.URL.Path {
    case "/api/v1/repos/o/r": w.WriteHeader(200); json.NewEncoder(w).Encode(gitea.Repository{Name:"r"})
    default:  w.WriteHeader(404) }}))
c := gitea.NewClient(gitea.SetURL(ts.URL+"/"), gitea.SetToken("t"), gitea.SetHTTPClient(ts.Client()))
```

## Threat Matrix

N/A — no routing, shell, subprocess, VCS/PR automation, executable-file classification, or process-integration boundary. The server speaks stdio JSON-RPC and makes outbound HTTPS calls; it executes no shell commands.

## Migration / Rollout

No migration required. Greenfield and purely additive. Revert = delete `cmd/`, `internal/`, restore `go.mod`/`go.sum` to dependency-free state. Commits are one-tool-per-unit.

## Open Questions

- [ ] Confirm `CallToolResultFor[Out]` embeds `CallToolResult` (so `toMCPError`'s base result binds trivially) — verify against v1.7.0 at apply; design isolates this to `mcp.AsResult`.
- [ ] Confirm `gitea.ListReposOptions`/`CreateRepoOption` exact field names in v0.25.1 at apply (no design impact — input types abstract them).
