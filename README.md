# mcp-gitea

[![Go Reference](https://pkg.go.dev/badge/github.com/manuog1994/mcp-gitea.svg)](https://pkg.go.dev/github.com/manuog1994/mcp-gitea)

A [Model Context Protocol](https://modelcontextprotocol.io) (MCP) server for [Gitea](https://gitea.com),
compatible with **Claude Code**, **OpenCode**, and **Codex**.

Exposes Gitea's REST API (repositories, issues, pull requests, organizations, releases, and more)
as MCP tools so AI assistants can manage your Gitea instance.

> Status: work in progress — see `openspec/changes/` for the active specification.
> Repository tools are available now; more domains (issues, PRs, orgs) follow.

## Requirements

- **Go** 1.26.3 or newer (module `go 1.26.3`)
- A reachable **Gitea** instance (self-hosted or [Gitea Cloud](https://about.gitea.com/products/cloud))
- A **Gitea access token** with the scopes required by the tools you want to use (see below)

## Configuration

The server reads its configuration from the environment. Both variables are **required**;
startup fails fast with a clear message naming the missing variable.

| Variable       | Description                                                        | Example                          |
|----------------|--------------------------------------------------------------------|----------------------------------|
| `GITEA_URL`    | Base URL of your Gitea instance (no trailing slash, no `/api/v1`). | `https://gitea.example.com`      |
| `GITEA_TOKEN`  | A Gitea API access token (sent as `Authorization: token <value>`). | `65eaa9c8ef52460d22a93307fe0...` |

The token is never logged: it is redacted in all startup output.

## Running

Build and run the stdio server:

```bash
# From the repository root
go build -o mcp-gitea ./cmd/mcp-gitea

GITEA_URL=https://gitea.example.com \
GITEA_TOKEN=<your-token> \
./mcp-gitea
```

…or run it directly without producing a binary:

```bash
GITEA_URL=https://gitea.example.com GITEA_TOKEN=<your-token> go run ./cmd/mcp-gitea
```

The server speaks MCP over **stdio**. It shuts down cleanly on `SIGINT` (exit code 0).

### Wiring into an MCP client

Add the server to your MCP client's configuration (example for Claude Code / OpenCode):

```json
{
  "mcpServers": {
    "mcp-gitea": {
      "command": "/absolute/path/to/mcp-gitea",
      "env": {
        "GITEA_URL": "https://gitea.example.com",
        "GITEA_TOKEN": "<your-token>"
      }
    }
  }
}
```

## Tools

All repository tools map Gitea API failures to MCP results with `IsError=true`
(never hard errors), so the model can read the message and self-correct.

| Tool             | What it does                                            | Gitea API                | Required token scope |
|------------------|---------------------------------------------------------|--------------------------|----------------------|
| `list_my_repos`  | List repos accessible to the authenticated user.        | `GET /user/repos`        | `read:repository`    |
| `get_repo`       | Fetch a single repo by owner and name.                  | `GET /repos/{o}/{r}`     | `read:repository`    |
| `list_user_repos`| List a user's repos by username.                        | `GET /users/{u}/repos`   | `read:repository`    |
| `create_repo`    | Create a repo owned by the authenticated user.          | `POST /user/repos`       | `write:repository`   |
| `delete_repo`    | Delete a repo by owner and name.                        | `DELETE /repos/{o}/{r}`  | `write:repository`   |

### Token scopes

Gitea access tokens use `<read|write>:<category>` scopes, where `write` **implies**
read as well. There is no separate delete scope — deletion is authorized by the
repository **write** scope. To keep a token least-privileged:

- **Read-only** (list/get tools): grant `read:repository`.
- **Create repositories**: grant `write:repository`.
- **Delete repositories**: also `write:repository` (deletion requires write).

Create a token under **User Settings → Applications → Manage Access Tokens**
(`https://<your-gitea>/user/settings/applications`). The token value is shown only
once.

## Development

```bash
go build ./...        # compile everything
go test ./...         # run the full test suite (httptest-backed, no live Gitea needed)
gofmt -l .            # must print nothing
go vet ./...          # must be clean
```

Tests exercise each tool against an in-process `httptest` Gitea mock and prove
end-to-end registration/discovery over an in-memory MCP transport, so no live
Gitea instance is required to run them.

## License

MIT — see [LICENSE](./LICENSE).
