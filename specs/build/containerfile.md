---
name: containerfile
description: Multi-component repos must have per-component Containerfiles with UBI bases
governs:
  - Containerfile
  - Containerfile.*
detection:
  requires_all:
    - file_not_exists: boilerplate/update.cfg
    - requires_any:
        - file_exists: Containerfile
        - file_contains:
            path: Makefile
            pattern: "Containerfile"
tier: structure
---

# Containerfile Patterns (Multi-Component)

## Requirements

Multi-component repositories using Containerfiles must satisfy:

1. **UBI base images**: Runtime stages must use Red Hat UBI images (`registry.access.redhat.com/ubi9/*`).
2. **Non-root user**: Final stage must set a non-root USER.
3. **Multi-stage builds**: Go components should use a builder stage separate from the runtime stage.

## Fix Instructions

- If a Containerfile uses a non-UBI base for the runtime stage, report the deviation with the current base image.
- If no USER directive exists, add one setting a non-root user.

## Variations

- Per-component Containerfiles (e.g., `Containerfile.processor`, `Containerfile.api`) are the expected pattern.
- Python components may use `ubi9/python-*` base images.
- Go components may use `ubi9/go-toolset` as the builder stage.
