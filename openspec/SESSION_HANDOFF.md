# Session Handoff — mcp-gitea

> Esta sesión se cerró para reiniciar el MCP server de Engram desde dentro del repo.
> La próxima sesión debe leer este archivo PRIMERO para recuperar el contexto completo.
> Generado: 2026-07-31.

## Goal

Crear un servidor MCP (Model Context Protocol) para Gitea en Go, compatible con
Claude Code, OpenCode y Codex, exponiendo la API REST v1 de Gitea como herramientas MCP.
Incluye tests y documentación. Método: SDD completo.

## Instructions (decisiones alineadas con el usuario — NO renegociar)

1. **Lenguaje/runtime**: Go 1.26.3 (darwin/arm64).
2. **Module path**: `github.com/manuog1994/mcp-gitea` (ya en go.mod).
3. **Git remote**: `git@github.com:manuog1994/mcp-gitea.git` (ya configurado).
4. **MCP SDK**: `github.com/modelcontextprotocol/go-sdk` (oficial, Anthropic+Google).
   NO usar `mark3labs/mcp-go` (se decidió la oficial por mantenibilidad a largo plazo).
5. **Cliente Gitea**: `code.gitea.io/sdk/gitea` (SDK oficial de Go).
6. **Alcance v1 (~60-80 tools)**: repositorios, archivos, branches, commits, releases,
   issues, labels, milestones, pull requests, reviews, organizaciones, teams, users,
   webhooks. **FUERA de alcance v1**: admin, actions/CI, packages registry, ActivityPub.
7. **Método**: SDD completo (propose → spec → design → tasks → apply → verify → archive).

### Session Preflight (cacheada, reutilizar sin volver a preguntar)

```yaml
execution_mode: auto              # gatekeeper corre tras cada fase, solo interrumpe si hay problema
artifact_store.mode: both         # OpenSpec + Engram (Engram se activa al reiniciar desde el repo)
delivery_strategy: auto-chain     # al dispararse riesgo en sdd-tasks, preguntar chain_strategy
review_budget_lines: 800
strict_tdd: true                  # resuelto por sdd-init: go test existe → TDD estricto activo
```

## Discoveries

- **Bloqueo de Engram (causa raíz + fix durable)**: el MCP server de Engram arrancó con
  cwd `/Users/manuelortegaliano/wa` (workspace padre), que tiene `.engram/config.json`
  → `esgara-replatform`, rechazando `project: "mcp-gitea"`. El sub-agent sdd-init creó
  `/Users/manuelortegagaliano/wa/mcp-gitea/.engram/config.json` con
  `{"project_name":"mcp-gitea"}`. **Al reiniciar la sesión desde dentro del repo,
  Engram resolverá a mcp-gitea automáticamente.** Confirmar con `mem_current_project`.
- **Testing capabilities detectadas**:
  - Unit: `go test` (stdlib `testing`).
  - Integration: `net/http/httptest` (stdlib) para mockear respuestas REST de Gitea.
  - Coverage: `go test -coverprofile=cover.out ./... && go tool cover -func=cover.out`.
  - E2E: no configurado (se evaluará en design si hace falta una instancia Gitea real).
  - Linter: `go vet` (golangci-lint sin configurar todavía).
- **strict_tdd: true** — el proyecto sigue TDD estricto. `sdd-apply` y `sdd-verify` DEBEN
  recibir la instrucción de modo TDD estricto y NO caer en modo estándar.

## Accomplished

- ✅ Repo bootstrap: `go.mod`, `.gitignore`, `LICENSE` (MIT), `README.md`, git remote.
- ✅ `openspec/config.yaml` inicializado con stack, scope, preflight, testing y rules por fase.
- ✅ Estructura OpenSpec: `openspec/specs/`, `openspec/changes/archive/`.
- ✅ `.atl/skill-registry.md` indexado.
- ✅ `.engram/config.json` creado (fix durable de resolución de proyecto).
- ✅ `sdd-init` completado (status partial solo por Engram; OpenSpec completo y correcto).

## Next Steps (para la próxima sesión)

1. **Verificar Engram resuelve a mcp-gitea**: `mem_current_project` debe devolver
   `mcp-gitea`. Si no, el reinicio no se hizo desde el repo correcto.
2. **Re-cachear los 3 topic keys de Engram** que el init no pudo guardar:
   - `sdd-init/mcp-gitea`
   - `sdd/mcp-gitea/testing-capabilities`
   - `skill-registry`
   (El contenido ya está en `openspec/config.yaml`; solo hay que reflejarlo en Engram.)
3. **Continuar el flujo SDD en modo auto**: lanzar `/sdd-explore` (o ir directo a
   `/sdd-propose`). `next_recommended` del init fue `explore` → `propose`.
   - Explore recomendado para descomponer los ~60-80 tools en dominios y secuenciar
     el primer slice (server skeleton + auth + un dominio piloto como repositories).
   - Como el scope ya está bien definido, saltar explore y hacer `/sdd-propose` directo
     para el primer change también es válido.
4. **Recordar el Review Workload Guard**: tras `sdd-tasks`, si el forecast marca riesgo
   o >800 líneas, aplicar `auto-chain` y preguntar `chain_strategy`
   (stacked-to-main vs feature-branch-chain) al usuario.
5. **Recordar Strict TDD**: al lanzar `sdd-apply`/`sdd-verify`, inyectar la instrucción
   TDD estricta (test runner: `go test ./...`).

## Relevant Files

- `go.mod` — module `github.com/manuog1994/mcp-gitea`, go 1.26.3.
- `openspec/config.yaml` — config SDD completa (stack, scope, preflight, testing, rules).
- `.atl/skill-registry.md` — índice de skills disponibles.
- `.engram/config.json` — fix durable de resolución de proyecto Engram.
- `README.md`, `LICENSE`, `.gitignore` — base del repo.
- `openspec/specs/.gitkeep`, `openspec/changes/archive/.gitkeep` — estructura OpenSpec.

## Commits hasta ahora

```
9a4ea31 chore(sdd): initialize openspec config, skill registry and engram project fix
734c337 chore: fix module path and remote to manuog1994/mcp-gitea
967c5e2 chore: add license, gitignore and readme
85c01aa chore: initialize go module
```
