---
name: agent-md
description: Repository should have a CLAUDE.md or AGENT.md for agentic context
governs:
  - CLAUDE.md
  - AGENT.md
  - AGENTS.md
detection:
  requires_any:
    - file_exists: go.mod
    - file_exists: Makefile
tier: presence
---

# Agent Context File

## Requirements

Repositories should have at least one agentic context file:

1. At least one of `CLAUDE.md`, `AGENT.md`, or `AGENTS.md` must exist in the repo root.

## Fix Instructions

- If none of these files exist, create a `CLAUDE.md` with a minimal structure. Include:
  - Project name and one-line description
  - Key commands (build, test, lint)
  - A reference to this repository-config system if the repo is a subscriber

## Variations

- File naming varies: `CLAUDE.md` (Claude Code), `AGENT.md` (generic), `AGENTS.md` (multi-agent). All are acceptable.
- Some repos use `@AGENTS.md` as the content of `CLAUDE.md` to redirect. This is acceptable.
- Content depth varies from minimal (just build commands) to comprehensive (architecture, testing guidelines, security model). All are acceptable.
