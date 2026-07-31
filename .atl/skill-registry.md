# Skill Registry — mcp-gitea

Index of skills available in this environment for the `mcp-gitea` project.
This is an INDEX, not a summary: sub-agents receive exact paths and read the
full `SKILL.md` source of truth when a skill is loaded.

Generated: 2026-07-31 by `sdd-init`.

## Scan sources

- User skills: `~/.config/opencode/skills/` (preferred), `~/.claude/skills/` (deduped)
- Project skills: none (greenfield project, no `skills/` or `.*/skills/` dirs yet)
- Convention files: none detected (`AGENTS.md`, `CLAUDE.md`, etc. absent)
- Excluded by rule: `sdd-*`, `_shared`, `skill-registry`

## Available skills

| Name | Trigger | Path | Scope |
|------|---------|------|-------|
| branch-pr | creating, opening, or preparing PRs for review | `~/.config/opencode/skills/branch-pr/SKILL.md` | user |
| chained-pr | PRs over 400 lines, stacked PRs, review slices | `~/.config/opencode/skills/chained-pr/SKILL.md` | user |
| cognitive-doc-design | writing guides, READMEs, RFCs, onboarding, architecture, or review-facing docs | `~/.config/opencode/skills/cognitive-doc-design/SKILL.md` | user |
| comment-writer | PR feedback, issue replies, reviews, Slack messages, or GitHub comments | `~/.config/opencode/skills/comment-writer/SKILL.md` | user |
| go-testing | Go tests, go test coverage, Bubbletea teatest, golden files | `~/.config/opencode/skills/go-testing/SKILL.md` | user |
| issue-creation | creating GitHub issues, bug reports, or feature requests | `~/.config/opencode/skills/issue-creation/SKILL.md` | user |
| judgment-day | judgment day, dual review, adversarial review, juzgar | `~/.config/opencode/skills/judgment-day/SKILL.md` | user |
| skill-creator | new skills, agent instructions, documenting AI usage patterns | `~/.config/opencode/skills/skill-creator/SKILL.md` | user |
| skill-improver | improve skills, audit skills, refactor skills, skill quality | `~/.config/opencode/skills/skill-improver/SKILL.md` | user |
| work-unit-commits | implementation, commit splitting, chained PRs, keeping tests/docs with code | `~/.config/opencode/skills/work-unit-commits/SKILL.md` | user |

## System / built-in skills

| Name | Trigger | Path | Scope |
|------|---------|------|-------|
| find-skills | discover and install skills ("how do I do X", "find a skill for X") | `~/.claude/skills/find-skills/SKILL.md` | system |
| customize-opencode | editing opencode config, agents, subagents, skills, plugins, MCP servers | `<built-in>` | system |

## SDD pipeline skills (excluded from the table above; invoked by orchestrator)

`_shared`, `skill-registry`, and the `sdd-*` family: `sdd-init`, `sdd-explore`,
`sdd-propose`, `sdd-spec`, `sdd-design`, `sdd-tasks`, `sdd-apply`, `sdd-verify`,
`sdd-archive`, `sdd-onboard`. All at `~/.config/opencode/skills/`.

## Notes for downstream phases

- **go-testing** is directly relevant: this is a Go project with `strict_tdd: true`. Prefer it when planning/writing tests in `sdd-apply` and `sdd-verify`.
- No project-level skills exist yet. If conventions emerge, place them in `mcp-gitea/.opencode/skills/` or `mcp-gitea/skills/` and re-run `skill-registry`.
