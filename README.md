# repository-config

Centralized configuration spec engine for SREP-managed repositories. Defines structural requirements as spec files, uses a deterministic Go-based resolver to match specs to repos, and provides an agent orchestration flow to detect drift and create PRs to fix it.

## How It Works

1. A subscriber repo points to this repo from its `CLAUDE.md` or `AGENT.md`
2. The **spec-resolver** binary evaluates each spec's detection rules against the subscriber repo to determine which specs apply
3. An agent validates the repo against matched specs, identifies drift, and fans out subagents to fix non-conflicting issues
4. Changes are pushed as a PR for maintainer review

See [AGENT.md](AGENT.md) for the full orchestration flow.

## Repository Structure

```
specs/          Spec definitions organized by concern (build, CI, testing, etc.)
tools/          Go spec-resolver binary and supporting packages
overrides/      Override mechanism docs and hook template
```

## Spec Resolver

Build and run:

```bash
cd tools
go build ./cmd/spec-resolver/
./spec-resolver -specs ../specs -repo /path/to/subscriber/repo
```

Output is JSON listing active specs, proposed changes to the cached manifest, and any overridden specs.

## Subscribing a Repo

1. Add to your `CLAUDE.md`:
   ```markdown
   ## Repository Configuration
   This repository subscribes to the repository-config spec system.
   Reference: https://github.com/tnierman/repository-config
   ```

2. Optionally create `.repository-config.yaml` for per-file overrides (see [override schema](overrides/override-schema.md))

3. Optionally install the [override enforcement hook](overrides/hook-template.sh) for hard override protection

## Enforcement Tiers

Specs use three tiers to balance consistency with maintainer autonomy:

- **Presence** — a file must exist (no content requirements)
- **Structure** — a file must contain specific keys/sections (additional content is repo-owned)
- **Boilerplate-managed** — content managed by boilerplate (agent verifies but advises `make boilerplate-update` to fix)
