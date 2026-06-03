---
name: tekton
description: Repos with Konflux builds should have Tekton pipeline definitions
governs:
  - .tekton/
detection:
  requires_all:
    - file_contains:
        path: Makefile
        pattern: "KONFLUX_BUILDS=true"
    - file_exists: .tekton
tier: presence
---

# Tekton Pipeline Configuration

## Requirements

Repos that set `KONFLUX_BUILDS=true` in their Makefile must have a `.tekton/` directory containing pipeline definitions.

1. The `.tekton/` directory must exist.
2. It must contain at least one pipeline YAML file.

## Fix Instructions

- If `.tekton/` exists but is empty, report the issue. Tekton pipeline files are complex and component-specific — do not generate them automatically.
- If `.tekton/` does not exist but `KONFLUX_BUILDS=true` is set, report the inconsistency.

## Variations

- Pipeline file naming varies by component (e.g., `<repo>-pull-request.yaml`, `<repo>-push.yaml`).
- Multi-component repos may have multiple pipeline pairs (one per component).
- Some repos have e2e pipeline variants alongside standard PR/push pipelines.

## Notes

This spec only checks for the presence of Tekton pipelines. Pipeline content validation is out of scope — pipeline definitions are highly component-specific and maintained by the Konflux platform.
