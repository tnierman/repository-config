---
name: dependabot
description: Repository must have a .github/dependabot.yml with at least a docker ecosystem entry
governs:
  - .github/dependabot.yml
detection:
  requires_any:
    - file_exists: go.mod
    - file_exists: Dockerfile
    - file_exists: build/Dockerfile
tier: structure
---

# Dependabot Configuration

## Requirements

The file `.github/dependabot.yml` must:

1. Exist in the repository.
2. Contain `version: 2`.
3. Include at least one `updates` entry with `package-ecosystem: "docker"`.
4. The docker entry must have:
   - `schedule.interval` set (typically `"weekly"`)
   - `labels` including `"ok-to-test"`

## Fix Instructions

- If the file is missing entirely, create `.github/dependabot.yml` with a docker ecosystem entry.
- If the docker ecosystem entry is missing, add one.
- If `labels` are missing the `"ok-to-test"` label, add it.
- Do NOT remove additional `updates` entries (e.g., `gomod` ecosystem) that the repo has added.

## Variations

- Boilerplate-managed repos may have `# BEGIN boilerplate-managed` / `# END boilerplate-managed` markers. Content within these markers is managed by boilerplate and should not be edited by the agent.
- CLI repos commonly add a `gomod` ecosystem entry alongside docker. This is acceptable.
- The `directory` field varies: boilerplate operators use `"/build"`, CLIs use `"/"`.
- Ignore rules for boilerplate images are repo-specific.

## Notes

For repos with boilerplate-managed markers, drift within the managed section should be reported with a recommendation to run `make boilerplate-update` rather than directly fixing.
