---
name: gitignore
description: Repository must have a .gitignore file
governs:
  - .gitignore
detection:
  requires_any:
    - file_exists: go.mod
    - file_exists: Makefile
tier: presence
---

# .gitignore

## Requirements

The repository must have a `.gitignore` file.

1. The file must exist in the repository root.

## Fix Instructions

- If missing, create a minimal `.gitignore` appropriate to the project type. For Go projects, at minimum ignore build output directories and common IDE files.

## Variations

- Content is entirely repo-specific. Different repos ignore different build artifacts, IDE files, and generated outputs.
- Boilerplate-consumer repos typically have more extensive ignore patterns (`.operator-sdk/`, `.venv/`, `saas-*-bundle/`).
