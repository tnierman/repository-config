---
name: makefile-boilerplate
description: Makefile must include boilerplate generated includes and enable FIPS
governs:
  - Makefile
detection:
  requires_all:
    - file_exists: boilerplate/update.cfg
    - file_contains:
        path: Makefile
        pattern: "include boilerplate/generated-includes\\.mk"
tier: structure
---

# Makefile Structure (Boilerplate Operators)

## Requirements

The root `Makefile` must contain all of the following lines (order relative to each other matters, but other content may appear between them):

1. `export KONFLUX_BUILDS=true` — must appear before the boilerplate include
2. `FIPS_ENABLED=true` — must appear before the boilerplate include
3. `include boilerplate/generated-includes.mk` — the boilerplate integration point
4. A `boilerplate-update` phony target:
   ```makefile
   .PHONY: boilerplate-update
   boilerplate-update:
   	@boilerplate/update
   ```

## Fix Instructions

- If `export KONFLUX_BUILDS=true` is missing, add it as the first non-comment line.
- If `FIPS_ENABLED=true` is missing, add it immediately before the `include boilerplate/generated-includes.mk` line.
- If the `boilerplate-update` target is missing, append it to the end of the file.
- If `include boilerplate/generated-includes.mk` is missing entirely, report this as a fundamental issue and do not attempt further fixes — the repo may not be a boilerplate subscriber.

## Variations

- Additional variables before the include line (e.g., `OPERATOR_NAME`, `SHELL :=`, `OPERATOR_DOCKERFILE`) are acceptable.
- Additional `.mk` includes (e.g., `include functions.mk`, `include test/integration/int-testing.mk`) are acceptable.
- Custom Make targets beyond the boilerplate-required ones are repo-owned and must not be modified.
