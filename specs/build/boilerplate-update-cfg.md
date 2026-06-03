---
name: boilerplate-update-cfg
description: boilerplate/update.cfg must exist and reference valid conventions
governs:
  - boilerplate/update.cfg
detection:
  file_exists: boilerplate/update.cfg
tier: structure
---

# Boilerplate Update Configuration

## Requirements

The file `boilerplate/update.cfg` must:

1. Exist in the repository root under `boilerplate/`.
2. Contain at least one convention reference, one per line.
3. The first line must be `openshift/golang-osd-operator` (the base convention for all boilerplate-consumer operators).

## Fix Instructions

- If the file is missing, this is a fundamental issue — report and do not attempt to fix.
- If `openshift/golang-osd-operator` is not the first convention listed, report the deviation.
- Do not add or remove convention lines — these are intentional choices by the repo maintainer.

## Variations

- Additional conventions after the base are acceptable and repo-specific. Common additions:
  - `openshift/golang-osd-e2e` — adds e2e testing support
  - `openshift/osd-container-image` — adds container image conventions

## Notes

This file drives the `make boilerplate-update` process. Changing conventions has cascading effects on the repo's build system.
