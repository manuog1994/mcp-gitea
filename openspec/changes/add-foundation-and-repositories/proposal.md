# Proposal: Foundation & Repositories Pilot

## Intent

Bootstrap the `mcp-gitea` MCP server: stand up the Go project foundation (stdio server, config, Gitea client, centralized error mapping, shared types) and prove the end-to-end pipeline on one domain — repositories (5 tools). This is the first deliverable slice; every later domain reuses the auth→SDK→error→MCP path and the shared `OwnerRepo`/`Pagination` types established here.

## Scope

### In Scope
- Project structure: `cmd/mcp-gitea/main.go`, `internal/{config,giteaclient,server,errors}`, `internal/tools/repos`
- MCP stdio server skeleton (`mcp.NewServer` + `server.Run(ctx, &mcp.StdioTransport{})`)
- Config: `GITEA_URL`, `GITEA_TOKEN` env vars, fail-fast validation at startup
- Gitea client wrapper (`gitea.NewClient(SetURL, SetToken)`), built once, DI-injected
- Centralized error mapping: `toMCPError(resp, err)` (401/403/404/409/422/5xx → `result.SetError`)
- Shared input types: `OwnerRepo` (owner + repo), `Pagination` (page + page_size, default **30**)
- 5 repo tools: `list_my_repos`, `get_repo`, `list_user_repos`, `create_repo`, `delete_repo`
- Tests: `httptest.Server` mock (canned Gitea JSON) wired via `SetHTTPClient`+`SetURL`; one per tool + client/config

### Out of Scope (deferred to later slices)
- fork / transfer / migrate repo operations
- Any other domain (files, branches, commits, releases, issues, labels, milestones, PRs, reviews, orgs, teams, users, webhooks)
- Streamable HTTP / SSE transport (deferred to slice 9)
- Real-Gitea e2e (no container configured)

## Capabilities

### New Capabilities
- `server-foundation`: MCP stdio server lifecycle, env-based config validation, Gitea client construction & DI, centralized Gitea→MCP error mapping (status-code → user message), and shared `OwnerRepo`/`Pagination` input types.
- `repositories`: 5 repository tools (`list_my_repos`, `get_repo`, `list_user_repos`, `create_repo`, `delete_repo`) over the Gitea SDK.

### Modified Capabilities
None — greenfield; `openspec/specs/` is empty (this is the first SDD change).

## Approach

Layered build (Tier 0 foundation → Tier 1 pilot): `config` → `giteaclient` → `errors` + shared types → `server` (registers tools) → `tools/repos` (one handler per tool). Each repo tool: parse typed input → call injected `*gitea.Client` → map response via `toMCPError` → return typed `Output` (SDK auto-infers JSON schema from Go struct tags; no hand-written schema). Client constructed once in `main`, passed by dependency injection — no package globals. Strict TDD per `openspec/config.yaml`: write the `httptest` canned-response test first, then the handler.

## Affected Areas

| Area | Impact | Description |
|------|--------|-------------|
| `cmd/mcp-gitea/main.go` | New | Entrypoint: load config → build client → run stdio server (~30 LOC) |
| `internal/config/` | New | Env load + fail-fast validation (~45 LOC) |
| `internal/giteaclient/` | New | `gitea.NewClient` wrapper, DI (~50 LOC) |
| `internal/server/` | New | `mcp.NewServer`, tool registration (~45 LOC) |
| `internal/errors/` | New | `toMCPError(resp, err)` status mapping (~60 LOC) |
| `internal/tools/repos/` | New | 5 tools + shared `OwnerRepo`/`Pagination` (~230 LOC) |
| `*_test.go` | New | `httptest` mock per tool + client/config (~230 LOC) |
| `go.mod` / `go.sum` | Modified | Add both SDK deps (first `go get`) |
| `README.md` | Modified | Setup + env vars (~40 LOC) |

**Total ≈ 670–730 LOC** — within the 800-line review budget; kept reviewable by strict TDD + one-tool-per-commit.

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| MCP Go SDK API churn (`NewClient` vararg, `AddTool` evolving) | Med | Pin a tag in go.mod; `httptest`/in-memory tests decouple from transport changes |
| Gitea pagination inconsistency (`Page` vs `*Page`) | Med | Normalize behind the shared `Pagination` input type |
| Budget creep past 800 LOC | Med | Strict TDD + one-tool-per-commit; explicitly defer fork/migrate/transfer |
| Token-scope confusion (create/delete need write scope) | Low | Document minimum scopes per tool in README |

## Rollback Plan

Foundation is purely additive — new files only, no existing source touched. To revert: delete `internal/` and `cmd/`, restore `go.mod`/`go.sum` to the dependency-free state, and remove `openspec/changes/add-foundation-and-repositories/`. No persisted data or migration impact. Commits are structured one-tool-per-unit, so rollback can stop at any granularity.

## Dependencies

- `github.com/modelcontextprotocol/go-sdk` (MCP, official) — first `go get` in this slice
- `code.gitea.io/sdk/gitea` (Gitea client, official) — first `go get` in this slice

## Success Criteria

- [ ] `go build ./...` succeeds; binary starts and serves the stdio MCP protocol
- [ ] `go test ./...` passes: ≥1 test per repo tool + config + client + error mapping
- [ ] All 5 repo tools registered and callable with typed inputs
- [ ] Error mapping returns `IsError=true` for 401/403/404/409/422/5xx with clear, model-actionable messages
- [ ] Authored LOC stays within the 800-line review budget

## Open Questions (non-blocking — resolved at spec/apply time)

- **Token scopes**: confirm exact minimum scopes (read vs write/delete) per tool — expected to be README documentation only, no code impact.
- **Optional env vars** (`GITEA_TIMEOUT`, `GITEA_SUDO`): defer to a later slice unless trivially free to add to the config struct.
