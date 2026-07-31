# Server Foundation Specification

## Purpose

Bootstrap layer of the `mcp-gitea` MCP server: env-based config validation, the
stdio server lifecycle, construction and dependency-injection of the Gitea
client, centralized Gitea→MCP error mapping, and the shared input types reused
by every tool domain.

## Requirements

### Requirement: Configuration Loading and Fail-Fast Validation

The system MUST read `GITEA_URL` and `GITEA_TOKEN` from the process environment.
The system SHALL refuse to start when either is missing or empty, returning a
clear, human-readable error naming the missing variable. The system MUST NOT
silently default the URL or token to empty or placeholder values. Optional
variables such as `GITEA_TIMEOUT` and `GITEA_SUDO` are out of scope and MUST NOT
be introduced.

#### Scenario: Both required variables present
- GIVEN `GITEA_URL` and `GITEA_TOKEN` are set to non-empty values
- WHEN the configuration is loaded
- THEN a valid config is returned containing both values
- AND startup proceeds

#### Scenario: A required variable is missing
- GIVEN `GITEA_TOKEN` is unset or empty
- WHEN configuration is loaded
- THEN startup fails with an error message naming `GITEA_TOKEN`

### Requirement: MCP Server Lifecycle over stdio

The system MUST construct an MCP server via `mcp.NewServer` exposing a server
name and version, and run it over stdio via `server.Run(ctx, &mcp.StdioTransport{})`.
The server MUST honor the context for cancellation and shut down cleanly when
the context is cancelled.

#### Scenario: Server starts and serves over stdio
- GIVEN a valid config and a constructed Gitea client
- WHEN the server is run with a stdio transport
- THEN the server starts and exchanges JSON-RPC over stdin/stdout

#### Scenario: Context cancellation stops the server
- GIVEN a running server
- WHEN the run context is cancelled
- THEN the server stops without a hard crash

### Requirement: Gitea Client Construction and Dependency Injection

The system MUST construct exactly one Gitea client via `gitea.NewClient`
configured with `SetURL` and `SetToken`. The client MUST be injected into tool
packages by dependency injection. The system MUST NOT expose the client or the
token through package-level global variables.

#### Scenario: Single client is injected into tools
- GIVEN startup has completed
- WHEN tools are registered
- THEN every tool receives the same client instance via injection
- AND no package-level mutable global holds the client

### Requirement: Centralized Gitea-to-MCP Error Mapping

The system MUST provide a single helper mapping a Gitea response/error pair to a
user-facing MCP error via `result.SetError(...)` with `IsError=true`. The
mapping MUST be: transport/network error → "unable to reach Gitea"; 401 →
unauthorized; 403 → forbidden; 404 → not found; 409 → conflict; 422 →
validation error; 5xx → Gitea server error. The helper MUST only return a hard
`error` for programmer or SDK bugs (e.g. a nil client), so the model can recover
from all API-level failures.

#### Scenario: 404 becomes a not-found MCP error
- GIVEN a tool call where the Gitea API returns HTTP 404
- WHEN the response is mapped
- THEN the MCP result has `IsError=true` and a not-found message
- AND the tool does not panic

#### Scenario: Network error becomes reachable MCP error
- GIVEN the Gitea API is unreachable (transport error)
- WHEN the response is mapped
- THEN the MCP result has `IsError=true` with an "unable to reach Gitea" message

### Requirement: Shared Input Types

The system MUST define a reusable `OwnerRepo` input with `owner` and `repo`
string fields, and a reusable `Pagination` input with `page` and `page_size`
integer fields. `Pagination` MUST default `page_size` to 30 when omitted, and
SHOULD default `page` to 1 when omitted.

#### Scenario: Pagination defaults applied
- GIVEN a Pagination input with `page_size` unset
- WHEN the input is parsed
- THEN `page_size` resolves to 30 and `page` resolves to 1

#### Scenario: OwnerRepo carries repository identity
- GIVEN a call that identifies a repository
- WHEN parsed as OwnerRepo
- THEN `owner` and `repo` are available as non-empty strings
