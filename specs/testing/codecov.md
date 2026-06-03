---
name: codecov
description: Go repos should have a .codecov.yml configuration file
governs:
  - .codecov.yml
detection:
  file_exists: go.mod
tier: presence
---

# Codecov Configuration

## Requirements

Go repositories must have a `.codecov.yml` file in the repo root.

1. The file must exist.

## Fix Instructions

- If the file is missing, create a minimal `.codecov.yml`. Do not prescribe specific coverage thresholds — those are the maintainer's choice.

## Variations

- Coverage targets, thresholds, and ignore patterns are entirely repo-specific.
- Some repos disable project/patch status checks; others enforce minimum thresholds. Both are acceptable.

## Notes

The presence of this file signals that the repo has considered its code coverage reporting configuration, even if the configuration is minimal.
