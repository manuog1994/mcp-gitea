# Tasks: Foundation & Repositories Pilot

> Change `add-foundation-and-repositories`. Strict TDD active (RED→GREEN→commit).
> Threat matrix: N/A (design §Threat Matrix) — no security RED tests.
> File-Changes coverage: go.mod/go.sum (1.1) · config (1.2–1.3) · shared (1.4–1.5)
> · errors (1.6–1.7) · giteaclient (1.8–1.9) · server (2.1–2.2) · main (2.3)
> · tools/repos (3.1–3.10) · README (4.1).

## Review Workload Forecast

| Field | Value |
|-------|-------|
| Estimated changed lines | ~670–730 |
| 400-line budget risk | Medium (crosses 400 guard; within 800 project budget) |
| Chained PRs recommended | Yes |
| Suggested split | PR1 foundation+server → PR2 read tools → PR3 write tools+docs |
| Delivery strategy | auto-chain |
| Chain strategy | stacked-to-main |

Decision needed before apply: No
Chained PRs recommended: Yes
Chain strategy: stacked-to-main
400-line budget risk: Medium

### Suggested Work Units

| Unit | Goal | Likely PR | Focused test command | Runtime harness | Rollback boundary |
|------|------|-----------|----------------------|-----------------|-------------------|
| 1 | Foundation: deps, config, shared, errors, client, server skeleton, main | PR1 | `go test ./internal/... && go build ./...` | `go run ./cmd/mcp-gitea` starts stdio, exits on SIGINT | revert go.mod/go.sum deps; delete `internal/{config,giteaclient,errors,shared,server}`, `cmd/` |
| 2 | Read repo tools: list_my_repos, get_repo, list_user_repos | PR2 | `go test ./internal/tools/repos/` | MCP `tools/call` over stdio vs httptest Gitea mock (200) | revert the 3 read-tool commits |
| 3 | Write repo tools + docs: create_repo, delete_repo, README | PR3 | `go test ./internal/tools/repos/ && go build ./...` | MCP `tools/call` create/delete over stdio vs mock | revert the 2 write-tool commits + README |

## Phase 1: Foundation Infrastructure

- [x] 1.1 `go get github.com/modelcontextprotocol/go-sdk@v1.7.0` + `code.gitea.io/sdk/gitea@v0.25.1`; pin in go.mod; `go build ./...` clean. [go.mod/go.sum]
- [x] 1.2 RED `internal/config/config_test.go`: both vars present → valid Config; missing/empty `GITEA_URL` or `GITEA_TOKEN` → error naming that var. [spec: config both-present / missing var]
- [x] 1.3 GREEN `internal/config/config.go`: `Load()` from env, fail-fast, `String()` → `URL=<url> Token=<redacted>`.
- [x] 1.4 RED `internal/shared/types_test.go`: `Defaults()` page 0→1 & page_size 0→30; OwnerRepo carries owner/repo. [spec: pagination defaults / OwnerRepo identity]
- [x] 1.5 GREEN `internal/shared/types.go`: `OwnerRepo`, `Pagination` (json+jsonschema tags), `Defaults()`.
- [x] 1.6 RED `internal/errors/errors_test.go`: table — `resp==nil`/`err!=nil`→unreachable; 401/403/404/409/422/5xx/other all `IsError=true` with mapped message. [spec: 404 not-found / network unreachable]
- [x] 1.7 GREEN `internal/errors/errors.go`: `toMCPError(resp, err) *mcp.CallToolResult` full switch.
- [x] 1.8 RED `internal/giteaclient/client_test.go`: `New(cfg)` returns a client hitting the configured URL with the token in the auth header (httptest probe). [spec: client DI, no globals]
- [x] 1.9 GREEN `internal/giteaclient/client.go`: `New(Config) *gitea.Client` via `SetURL`+`SetToken`, single instance.

## Phase 2: Server Skeleton & Wiring

- [x] 2.1 RED `internal/server/server_test.go`: `New(client)` builds server; `Run` returns when ctx cancelled (no crash). [spec: stdio lifecycle / ctx cancel]
- [x] 2.2 GREEN `internal/server/server.go`: `New(client)`→`mcp.NewServer` (name+version); expose tool-registration seam; `Run(ctx, &mcp.Stdio{})`.
- [x] 2.3 Create `cmd/mcp-gitea/main.go`: `config.Load` → `giteaclient.New` → `server.New` → `server.Run`; `go build ./...` clean.

## Phase 3: Repository Tools (one-tool-per-commit, TDD each)

- [x] 3.1 RED `list_my_repos`: httptest 200 → repo page (page_size 30) + 401 → `IsError` unauthorized. [spec: list_my_repos 200 / unauthorized]
- [x] 3.2 GREEN: `ListMyRepos` (`Pagination` in, apply `Defaults()`) → SDK `ListMyRepos` → typed Out; register in `server.New`.
- [x] 3.3 RED `get_repo`: httptest 200 → repo object + 404 → `IsError` not found. [spec: get_repo 200 / missing repo]
- [x] 3.4 GREEN: `GetRepo` (`OwnerRepo`) → SDK `GetRepo(owner,repo)` → typed Out; register in `server.New`.
- [x] 3.5 RED `list_user_repos`: httptest 200 → user repos + 404 → `IsError` not found. [spec: list_user_repos 200 / unknown user]
- [x] 3.6 GREEN: `ListUserRepos` (`username`+`Pagination`) → SDK `ListUserRepos(user,opt)` → typed Out; register.
- [ ] 3.7 RED `create_repo`: httptest 200 → created repo + 422 (missing name) → `IsError` validation. [spec: create_repo 200 / validation failure]
- [ ] 3.8 GREEN: `CreateRepo` (`name`+opts, write scope) → SDK `CreateRepo(opt)` → typed Out; register.
- [ ] 3.9 RED `delete_repo`: httptest 204 → success confirmation + 403 → `IsError` forbidden. [spec: delete_repo 204 / forbidden]
- [ ] 3.10 GREEN: `DeleteRepo` (`OwnerRepo`, delete scope) → SDK `DeleteRepo(owner,repo)` → confirmation Out; register.

## Phase 4: Documentation & Verification

- [ ] 4.1 Update `README.md`: env setup (`GITEA_URL`/`GITEA_TOKEN`) + per-tool min token scopes (read vs write/delete).
- [ ] 4.2 Final verify: `go build ./... && go test ./...` green; all 5 repo tools registered & callable with typed inputs. [spec: pipeline contract success + error-surfaced]
