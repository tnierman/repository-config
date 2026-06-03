---
name: fips
description: Boilerplate operators must enable FIPS-compliant builds
governs:
  - Makefile
detection:
  requires_all:
    - file_exists: boilerplate/update.cfg
    - file_contains:
        path: Makefile
        pattern: "FIPS_ENABLED"
tier: structure
---

# FIPS Build Requirements

## Requirements

Boilerplate-consumer operator repos must enable FIPS-compliant builds:

1. `FIPS_ENABLED=true` must be set in the Makefile before the boilerplate include line.

## Fix Instructions

- If `FIPS_ENABLED=true` is missing from the Makefile, add it before the `include boilerplate/generated-includes.mk` line.

## Variations

- Some repos additionally set `GOEXPERIMENT=boringcrypto` and FIPS build tags in their Dockerfile or Makefile. These are acceptable additions but not required by this spec — the boilerplate framework handles FIPS build configuration when `FIPS_ENABLED=true` is set.

## Notes

FIPS enablement is a compliance requirement for managed OpenShift services. The `FIPS_ENABLED` flag tells the boilerplate build system to use FIPS-compliant cryptographic libraries.
