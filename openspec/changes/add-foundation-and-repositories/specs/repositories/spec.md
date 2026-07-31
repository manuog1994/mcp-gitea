# Repositories Specification

## Purpose

Defines the five repository tools exposed by the `mcp-gitea` MCP server. Each
tool parses typed input, invokes the injected Gitea client, maps errors through
the centralized helper, and returns a typed Output whose JSON schema is inferred
from Go struct tags. Tools depend on the `OwnerRepo` and `Pagination` shared
input types defined by the `server-foundation` capability.

## Requirements

### Requirement: Repository Tool Pipeline Contract

Every repository tool MUST follow the same pipeline: parse typed input →
validate required fields → call the injected Gitea client → map any error via
`toMCPError` → return a typed Output. The JSON schema for each Output MUST be
auto-inferred from Go struct tags; hand-written schemas MUST NOT be required.

#### Scenario: Successful tool call
- GIVEN a valid typed input and a reachable Gitea API
- WHEN the tool runs
- THEN it calls the injected client and returns a typed Output

#### Scenario: Error is surfaced, not thrown
- GIVEN the Gitea API returns an error status
- WHEN the tool runs
- THEN the tool maps it via `toMCPError` and returns an MCP result with `IsError=true`

### Requirement: list_my_repos Tool

Input: `Pagination` (optional `page`, `page_size`; defaults page=1,
page_size=30). Maps to `gitea.ListMyRepos`. Output: a list of repository objects
owned by or accessible to the authenticated user, paginated. Errors mapped via
`toMCPError`.

#### Scenario: Returns the authenticated user's repositories
- GIVEN a valid token and `page=1`
- WHEN `list_my_repos` is called
- THEN it returns a page of repositories using `page_size=30`

#### Scenario: Unauthorized token
- GIVEN an invalid token
- WHEN `list_my_repos` is called
- THEN the result has `IsError=true` with an unauthorized message (401)

### Requirement: get_repo Tool

Input: `OwnerRepo` (`owner` and `repo`, both required). Maps to
`gitea.GetRepo(owner, repo)`. Output: a single repository object. Errors mapped
via `toMCPError`.

#### Scenario: Fetches an existing repository
- GIVEN a valid `owner` and `repo`
- WHEN `get_repo` is called
- THEN it returns the repository object

#### Scenario: Missing repository
- GIVEN a non-existent `owner`/`repo`
- WHEN `get_repo` is called
- THEN the result has `IsError=true` with a not-found message (404)

### Requirement: list_user_repos Tool

Input: `username` (string, required) and `Pagination` (optional). Maps to
`gitea.ListUserRepos(user, opt)`. Output: a paginated list of repositories owned
by the given user (public, plus private ones the token can see). Errors mapped
via `toMCPError`.

#### Scenario: Lists a user's repositories
- GIVEN a valid `username`
- WHEN `list_user_repos` is called
- THEN it returns a paginated list of that user's repositories

#### Scenario: Unknown user
- GIVEN a non-existent `username`
- WHEN `list_user_repos` is called
- THEN the result has `IsError=true` with a not-found message (404)

### Requirement: create_repo Tool

Input: `name` (string, required); optional `description`, `private`,
`auto_init`, and other Gitea creation fields. Maps to `gitea.CreateRepo(opt)`.
Output: the created repository object. Requires a write-scoped token. Errors
mapped via `toMCPError`.

#### Scenario: Creates a repository
- GIVEN `name` set and a write-scoped token
- WHEN `create_repo` is called
- THEN it returns the created repository object

#### Scenario: Validation failure on missing name
- GIVEN `name` is empty
- WHEN `create_repo` is called
- THEN the result has `IsError=true` with a validation message (422)

### Requirement: delete_repo Tool

Input: `OwnerRepo` (`owner` and `repo`, both required). Maps to
`gitea.DeleteRepo(owner, repo)`. Output: a success confirmation (Gitea returns
no body on success). Requires a write/delete-scoped token. Errors mapped via
`toMCPError`.

#### Scenario: Deletes a repository
- GIVEN a valid `owner`/`repo` and a delete-scoped token
- WHEN `delete_repo` is called
- THEN it returns a success confirmation

#### Scenario: Forbidden deletion
- GIVEN a read-only token
- WHEN `delete_repo` is called
- THEN the result has `IsError=true` with a forbidden message (403)
