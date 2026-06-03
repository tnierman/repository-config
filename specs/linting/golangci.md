---
name: golangci
description: Go repos should have a golangci-lint configuration file
governs:
  - .golangci.yml
  - .golangci.yaml
detection:
  file_exists: go.mod
tier: presence
---

# GolangCI-Lint Configuration

## Requirements

Go repositories must have a golangci-lint configuration file (`.golangci.yml` or `.golangci.yaml`).

1. At least one of `.golangci.yml` or `.golangci.yaml` must exist in the repo root.

## Fix Instructions

- If neither file exists, create a minimal `.golangci.yml` enabling a baseline set of linters. Do not prescribe specific linters — the maintainer should choose based on project needs.

## Variations

- Linter selection is entirely repo-specific. Common linters across the org include: `errcheck`, `gosec`, `govet`, `ineffassign`, `staticcheck`, `unused`.
- Config format version (v1 vs v2) varies and is acceptable.
- Custom exclude rules and per-file overrides are repo-owned.

## Notes

Boilerplate-consumer repos may receive lint configuration via the boilerplate framework. If golangci config is boilerplate-managed, the spec verifies presence only.
