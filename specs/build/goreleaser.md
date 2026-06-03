---
name: goreleaser
description: Go CLI repos must have a goreleaser config for multi-platform builds
governs:
  - .goreleaser.yml
  - .goreleaser.yaml
detection:
  requires_all:
    - file_exists: go.mod
    - file_not_exists: boilerplate/update.cfg
    - requires_any:
        - file_exists: .goreleaser.yml
        - file_exists: .goreleaser.yaml
tier: structure
---

# GoReleaser Configuration (CLI Tools)

## Requirements

Go CLI repositories (non-boilerplate, non-operator) must have a GoReleaser config (`.goreleaser.yml` or `.goreleaser.yaml`) that satisfies:

1. **Multi-platform builds**: Must build for at least `linux/amd64` and `linux/arm64`.
2. **Static linking**: Must set `CGO_ENABLED=0` in the build environment for reproducible static binaries.
3. **Version injection**: Must use `ldflags` to inject version information at build time.

## Fix Instructions

- If the goreleaser config is missing both linux/amd64 and linux/arm64, add the missing GOOS/GOARCH entries.
- If `CGO_ENABLED=0` is not in the build env, add it.
- If no ldflags are defined, add a version-injection ldflag based on the repo's version package pattern.

## Variations

- Building for `darwin/amd64` and `darwin/arm64` is common and acceptable.
- GoReleaser v1 vs v2 config format differences are both acceptable.
- Archive naming conventions are repo-specific.
