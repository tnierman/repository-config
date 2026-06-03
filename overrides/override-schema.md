---
name: override-schema
description: Documents the .repository-config.yaml format for subscriber-side overrides
---

# Override Schema

## Overview

Subscriber repos can declare per-file overrides to specs by placing a `.repository-config.yaml` file in their root directory. Overrides tell the spec system "do not enforce this spec on these files."

Overrides are enforced at two layers:
1. **Soft**: The spec-resolver subtracts overridden specs from its output. The agent never receives instructions to check or fix those files.
2. **Hard**: A PreToolCall hook (see `hook-template.sh`) blocks Write/Edit operations on overridden files, preventing accidental modification even if the agent attempts it.

## File Location

`.repository-config.yaml` in the subscriber repo root.

## Schema

```yaml
version: 1

overrides:
  - spec: <spec-name>        # Must match a spec's `name` field in its frontmatter
    files:                    # List of file paths this override protects
      - <file-path>
    reason: <string>          # Human-readable justification
    approved-by: <github-username>
    approved-date: <YYYY-MM-DD>
```

## Example

```yaml
version: 1

overrides:
  - spec: dependabot
    files:
      - .github/dependabot.yml
    reason: "Custom dependabot config required for additional package ecosystems"
    approved-by: tnierman
    approved-date: 2026-05-15

  - spec: golangci
    files:
      - .golangci.yml
    reason: "Project requires custom linter set due to generated code patterns"
    approved-by: clcollins
    approved-date: 2026-04-01
```

## Field Reference

| Field | Required | Description |
|-------|----------|-------------|
| `version` | yes | Schema version. Must be `1`. |
| `overrides` | no | List of override entries. Omit or leave empty if no overrides. |
| `overrides[].spec` | yes | Name of the spec being overridden. Must match a spec file's `name` frontmatter field. |
| `overrides[].files` | yes | File paths this override applies to. Should be a subset of the spec's `governs` list. |
| `overrides[].reason` | yes | Why this override exists. Reviewed by humans during PR review. |
| `overrides[].approved-by` | yes | GitHub username of the person who approved the override. |
| `overrides[].approved-date` | yes | ISO 8601 date when the override was approved. |

## Semantics

- An override means "do not enforce this spec's requirements on these files."
- Overrides apply to specific files, not to entire specs. If a spec governs files A and B, overriding file A still enforces the spec on file B.
- Overrides do NOT suppress conflict detection. If two specs govern the same file and one is overridden, the other still applies.
- The spec-resolver warns about overrides older than 6 months. Stale overrides should be reviewed to confirm they're still necessary.
