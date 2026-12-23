# AGENTS.md

This file provides guidance to AI coding agents (Claude Code, Codex, Cursor, GitHub Copilot) when working with code in this repository.

## Project Overview

A documentation repository that serves as the single source of truth for software engineering standards. It contains 80+ Markdown files organized hierarchically and includes two Go-based automation tools that transform this documentation into GitHub Wiki pages and AI assistant rule files (for Claude Code, Cursor, Codex, and GitHub Copilot).

## Build, Test, and Validate

There is no Makefile. The two Go tools are built and tested independently:

```bash
# update-wiki tool (Go 1.26.2) — syncs docs to GitHub Wiki
cd .github/workflows/update-wiki
go build -o update-wiki ./...
go test ./...

# generate-ai-rules tool (Go 1.26.2) — generates AI rule files from docs
cd .github/workflows/generate-ai-rules
go build -o generate-ai-rules ./...
go test ./...

# TOC sync validation (run from repo root)
bash .github/workflows/sync-docs/check-toc-sync.sh
```

Run the built `generate-ai-rules` binary from the repository root, not its own directory: it reads docs relative to `--source` (default `.`) and writes the git-ignored `claude/`, `cursor/`, `codex/`, `copilot/` directories to `--output` (default `.`).

## Architecture

### Documentation Flow

```
Markdown files (source of truth)
  ├─→ update-wiki tool ─→ GitHub Wiki (flattened links, absolute image URLs)
  ├─→ generate-ai-rules tool ─→ 'generated' branch (claude/, cursor/, codex/, copilot/)
  │   ├── Claude Code, Cursor, Codex, GitHub Copilot rule files
  │   ├── Static assets (agents, commands, skills, hooks) ─→ copied to 'generated' branch
  │   └── aisync-source.yaml ─→ source definition for aisync users
  ├─→ .claude-plugin/marketplace.json ─→ Claude Code plugin marketplace
  └─→ aisync (external tool) ─→ downloads from 'generated' branch to ~/.claude/, ~/.cursor/, etc.
```

The generated rule directories (`claude/`, `cursor/`, `codex/`, `copilot/`) do **not** exist on `main`. They live only on the `generated` branch, which is updated automatically by the `generate-ai-rules.yaml` workflow.

### Go Tools

- **`update-wiki`** (`.github/workflows/update-wiki/main.go`): Converts relative markdown links to Wiki-flat format (preserving any `#anchor` fragment) and resolves image paths to GitHub raw content URLs.
- **`generate-ai-rules`** (`.github/workflows/generate-ai-rules/`): Parses documentation, extracts sections, and formats them into AI-assistant-specific rule files. `config.go` lists each rule file's source docs by path, so renaming or moving one of those docs means updating it. Tests cover the parser, formatter, and `main`; `scaffold_test.go` compiles and runs the Go examples in `commands/scaffold-go-project.md`, so `go test ./...` fails when those examples break.
- **`.sonarcloud.properties`**: tells SonarQube Cloud that `*_test.go` files are tests, so their tables do not count as duplicated code

### Static Assets (on `main`)

Hand-written files that the workflow copies to the `generated` branch alongside auto-generated rules:

- `.github/workflows/generate-ai-rules/agents/` — 7 Claude Code agent files
- `.github/workflows/generate-ai-rules/commands/` — 8 Claude Code slash commands
- `.github/workflows/generate-ai-rules/skills/` — 5 Cursor skills
- `.github/workflows/generate-ai-rules/hooks/` — 1 Claude Code hook

### Generated Output (on `generated` branch)

The `generated` branch contains the distributable rule files:
- `claude/rules/` — 15 rule files (`.md`) — auto-generated from docs
- `claude/commands/` — 8 slash commands — copied from static assets
- `claude/agents/` — 7 agents — copied from static assets
- `claude/hooks/` — 1 hook — copied from static assets
- `cursor/rules/` — 15 rule files (`.mdc`) — auto-generated from docs
- `cursor/skills/` — 5 skills — copied from static assets
- `copilot/instructions/` — 15 instruction files (`.instructions.md`) — auto-generated with `applyTo` frontmatter
- `codex/` — a small `AGENTS.md` index, complete `instructions/*.md`, and `rules/default.rules` — auto-generated
- `aisync-source.yaml` — source definition for aisync users

### Distribution

- **[aisync](https://github.com/rios0rios0/aisync)** — CLI tool that syncs rules across devices: `aisync source add guide --source-repo rios0rios0/guide --branch generated`
- **Claude Code Plugin Marketplace** — `/plugin marketplace add rios0rios0/guide`

## Critical Constraints

### Navigation File Sync

`README.md`, `Home.md`, and `_Sidebar.md` all contain a table of contents that **must stay in sync** (same labels and hierarchy; link targets may differ). The `sync-docs.yaml` workflow enforces this on every PR. Always run `bash .github/workflows/sync-docs/check-toc-sync.sh` after modifying any of these three files.

### EditorConfig

All files: 2-space indentation, LF line endings, UTF-8, final newline, trim trailing whitespace.

### File Naming

Documentation files use hyphens (e.g., `Backend-Design.md`). Directories use `&` for compound names (e.g., `Agile-&-Culture/`).

## GitHub Actions Workflows

| Workflow | Trigger | Purpose |
|----------|---------|---------|
| `update-wiki.yml` | Push to `main`, manual | Syncs docs to GitHub Wiki |
| `generate-ai-rules.yaml` | Push to `main` (doc paths), manual | Regenerates AI rules on `generated` branch |
| `sync-docs.yaml` | PR with `.md` changes | Validates TOC sync |
| `checks.yaml` | PR to `main` | Runs shared checks via reusable workflow in `rios0rios0/pipelines` |
| `claude-review.yaml` | PR opened/synchronize/ready_for_review/reopened | AI-assisted PR review; calls `reusable-claude-review.yaml` in `rios0rios0/pipelines` |
| `claude-mention.yaml` | Issue/PR comments, issue events, PR reviews | Claude Code automation for issues and PRs; calls `reusable-claude-mention.yaml` in `rios0rios0/pipelines` |
| `release.yaml` | Push to `main` | Automated release via reusable workflow |

<!-- chlog:start -->
## Changelog (chlog) — MANDATORY

If the repository you are working in uses chlog (a `.chlog.yaml` or `.chlog.yml`
config file, or a `.changes/` directory, exists at the project root), the
following is binding and ALWAYS applies: whenever you make ANY change, you MUST
create a changelog fragment as part of the same change — automatically, without
being asked, before committing.

- Do NOT edit CHANGELOG.md directly; it is generated from fragments.
- Create the fragment with:
  `chlog new --kind <Kind> --body '<past-tense description>'`
- Write an apostrophe inside the single-quoted body as `'\''`.
- Valid kinds: Added, Changed, Deprecated, Removed, Fixed, Security
- Choose the kind that best matches the change (e.g., new feature → Added,
  bug fix → Fixed, behavior change → Changed, removal → Removed, security fix → Security).
- If the change is backward-INCOMPATIBLE with the public API (a breaking
  change), you MUST add the `--breaking` flag:
  `chlog new --kind <Kind> --breaking --body '<past-tense description>'`.
  This is the ONLY thing that triggers a major version bump — the kind alone
  never does (per SemVer, major = incompatible change). When unsure whether a
  change breaks compatibility, ask the user instead of guessing.
- Fragments are YAML files in `.changes/unreleased/`; stage them with your commit.
- `chlog check` fails the build when a fragment is missing — never skip it.
<!-- chlog:end -->
