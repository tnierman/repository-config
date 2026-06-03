# repository-config

Centralized configuration spec engine for SREP-managed repositories. This repo defines structural requirements that subscriber repos must satisfy, a deterministic Go-based spec resolver that matches specs to repos, and an agent orchestration flow that detects drift and creates PRs to fix it.

## System Overview

- **specs/** contains spec files defining structural requirements (the "what")
- **tools/** contains the Go spec-resolver binary (the "how")
- **overrides/** contains schema docs and a hook template for subscriber-side overrides

Specs use a three-tier enforcement model:
1. **Presence** — a file must exist (no content requirements)
2. **Structure** — a file must contain specific keys/sections/lines (additional content is repo-owned)
3. **Boilerplate-managed** — content managed by the boilerplate framework (agent verifies but does not fix; advises `make boilerplate-update`)

## Execution Flow

When running against a subscriber repo (nightly or ad-hoc):

### Step 1: Gate

Verify the subscriber repo has a clean git checkout. If there are uncommitted changes, abort with an error. This prevents the agent from conflating work-in-progress with spec-driven changes.

```bash
if [ -n "$(git -C "$REPO_PATH" status --porcelain)" ]; then
  echo "ERROR: Repository has uncommitted changes. Commit or stash before running." >&2
  exit 1
fi
```

### Step 2: Fetch Reference Repo

Shallow clone this repository to a temporary directory:

```bash
REFDIR=$(mktemp -d)
git clone --depth=1 https://github.com/tnierman/repository-config.git "$REFDIR"
```

### Step 3: Resolve Specs

Run the spec-resolver binary. It evaluates detection rules from each spec file against the subscriber repo, subtracts overrides, and compares to the cached manifest.

```bash
spec-resolver -specs "$REFDIR/specs" -repo "$REPO_PATH"
```

Output is JSON:
```json
{
  "active": ["build/makefile.md", "ci/dependabot.md", ...],
  "proposed_additions": [],
  "proposed_removals": [],
  "overridden": [{"spec": "golangci", "reason": "Custom lint rules"}]
}
```

**If `proposed_additions` or `proposed_removals` are non-empty**: the resolver detected that the repo's structure has changed since the last run. Create a separate PR updating `.repository-config/resolved-specs.yaml` — do NOT enforce new/removed specs until the maintainer merges that PR.

**The `active` list is the authoritative set of specs to enforce.** It comes from the cached manifest, not from live detection. This ensures new specs are never silently enforced.

### Step 4: Validate Specs

For each spec in the `active` list, read the spec file from the reference repo. Fan out one subagent per spec. Each subagent:

1. Reads the spec's **Requirements** section
2. Checks whether the subscriber repo satisfies each requirement
3. Reports findings: compliant, or drift with a description of what's wrong and what should change
4. Makes NO changes

Collect all findings before proceeding.

### Step 5: Diff Resolution

Examine all proposed changes from the validation phase:

1. Group changes by file path
2. If two specs propose changes to the same file, flag as a **conflict**
3. Partition changes into:
   - **Non-conflicting**: can be applied independently
   - **Conflicting**: skipped and reported

**Dry-run mode**: if the `--dry-run` flag is set, output the report here and exit without making changes.

### Step 6: Apply Changes

Fan out subagents to apply non-conflicting changes. Each subagent:

1. Makes the change described in the validation finding
2. Records which spec file triggered the change (for traceability in the commit/PR)

### Step 7: Post-Change Validation

Re-run the validation phase (Step 4) against the modified repo. If new drift is found:

1. Run diff resolution again
2. Apply any new non-conflicting fixes
3. Re-validate

Cap at **3 iterations** to prevent infinite loops. If drift persists after 3 iterations, report the remaining issues without further changes.

### Step 8: Push for Review

1. Create a new branch: `spec-compliance-<short-hash>-<YYYYMMDD-HHMMSS>`
   - `<short-hash>` is derived from the set of active specs (for deduplication)
   - `<YYYYMMDD-HHMMSS>` is the current UTC timestamp
2. Commit all changes with a message referencing the spec files
3. Push the branch and create a PR

The PR description must include:
- **Changes made**: which specs triggered which file changes
- **Conflicts skipped**: which specs conflicted and on which files
- **Overrides respected**: which specs were skipped due to `.repository-config.yaml` overrides
- **Remaining drift**: any issues that couldn't be resolved

## Subscriber Setup

To subscribe a repo to this system, add to its `CLAUDE.md` or `AGENT.md`:

```markdown
## Repository Configuration

This repository subscribes to the repository-config spec system.
Reference: https://github.com/tnierman/repository-config

To run spec compliance: clone the reference repo and execute:
  spec-resolver -specs <ref-repo>/specs -repo .
```

Optionally, create `.repository-config.yaml` for per-file overrides (see `overrides/override-schema.md`).

Optionally, install the override enforcement hook (see `overrides/hook-template.sh`) in `.claude/settings.json` for hard override enforcement during ad-hoc agent runs.

## Spec File Format

Each spec in `specs/` is a Markdown file with YAML frontmatter:

```yaml
---
name: unique-spec-name
description: One-line description
governs:
  - path/to/file
  - other/path
detection:
  requires_all:
    - file_exists: some/indicator
    - file_contains:
        path: Makefile
        pattern: "some pattern"
tier: structure  # or: presence, boilerplate-managed
---
```

Body sections:
- **Requirements** — structural rules the repo must satisfy
- **Fix Instructions** — what the agent should do when drift is found
- **Variations** — acceptable deviations that are NOT drift
- **Notes** — additional context

### Detection Rules

The `detection` block determines whether a spec applies to a given repo. Rules are evaluated by the Go spec-resolver binary:

| Rule | Description |
|------|-------------|
| `file_exists: <path>` | True if file or directory exists |
| `file_not_exists: <path>` | True if file or directory does NOT exist |
| `file_contains: {path, pattern}` | True if file contains a regex match |
| `go_module: true` | True if `go.mod` exists |
| `requires_all: [...]` | All sub-rules must be true (AND) |
| `requires_any: [...]` | At least one sub-rule must be true (OR) |
