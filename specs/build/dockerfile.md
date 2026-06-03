---
name: dockerfile
description: Dockerfile must use UBI9 base image and run as non-root
governs:
  - Dockerfile
  - build/Dockerfile
detection:
  requires_all:
    - file_exists: boilerplate/update.cfg
    - requires_any:
        - file_exists: Dockerfile
        - file_exists: build/Dockerfile
tier: structure
---

# Dockerfile Pattern (Boilerplate Operators)

## Requirements

The primary operator Dockerfile (at `Dockerfile` or `build/Dockerfile`) must satisfy:

1. **UBI9 runtime base**: The final stage FROM must use `registry.access.redhat.com/ubi9/ubi-minimal` (any tag).
2. **Non-root user**: Must include a `USER` directive setting a non-root user before or after the `ENTRYPOINT`.
3. **ENTRYPOINT defined**: Must have an explicit `ENTRYPOINT`.
4. **Labels**: Must include `io.openshift.managed.name` and `io.openshift.managed.description` labels.

## Fix Instructions

- If the final FROM uses `ubi8/ubi-minimal`, update to `ubi9/ubi-minimal` with the latest 9.x tag.
- If the builder FROM uses `quay.io/app-sre/boilerplate:`, update to `quay.io/redhat-services-prod/openshift/boilerplate:`. Preserve the existing version tag.
- If no `USER` directive exists, add `USER ${USER_UID}` (or `USER nonroot:nonroot`) before `ENTRYPOINT`.
- If managed labels are missing, add them based on the operator name derived from the repo.

## Variations

- Builder stage may use the boilerplate image (`quay.io/redhat-services-prod/openshift/boilerplate:image-v*`) or `ubi9/go-toolset`. Both are acceptable.
- Dockerfile location at `build/Dockerfile` is acceptable if the Makefile's `OPERATOR_DOCKERFILE` variable points to it.
- Additional ENV, ARG, or COPY directives are repo-owned.
- Additional Dockerfiles for other purposes (OLM registry, package manifests) are not governed by this spec.

## Notes

The boilerplate builder image version tag (e.g., `image-v8.3.5`) is managed by dependabot and boilerplate updates. This spec does not prescribe a specific version.
