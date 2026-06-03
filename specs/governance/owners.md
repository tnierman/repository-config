---
name: owners
description: Repository must have an OWNERS file with approvers, reviewers, and maintainers
governs:
  - OWNERS
detection:
  requires_any:
    - file_exists: go.mod
    - file_exists: Makefile
    - file_exists: deploy
tier: structure
---

# OWNERS File Structure

## Requirements

The root `OWNERS` file must:

1. Exist in the repository root.
2. Be valid YAML.
3. Contain at least two of these three sections: `approvers`, `reviewers`, `maintainers`.
4. No section should be empty.

## Fix Instructions

- If OWNERS is missing, create it with empty `approvers`, `reviewers`, and `maintainers` sections and a TODO comment for the maintainer to populate.
- If a required section is missing, add it as an empty list with a TODO comment.
- Do NOT modify existing usernames or team aliases — those are repo-specific.
- Do NOT reorder existing entries.

## Variations

- Some repos use team aliases (e.g., `srep-functional-team-rocket`) defined in `OWNERS_ALIASES`. Both direct usernames and aliases are acceptable.
- Leading YAML document marker (`---`) is optional.
- Section ordering varies across repos. All orderings are acceptable.
