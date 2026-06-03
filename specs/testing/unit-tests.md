---
name: unit-tests
description: Go repos must have unit test files alongside source code
governs: []
detection:
  file_exists: go.mod
tier: structure
---

# Unit Test Requirements

## Requirements

Go repositories must have unit tests:

1. At least one `*_test.go` file must exist in the repository (excluding `vendor/`).
2. `go test ./...` must be a valid command (tests must compile, even if some are skipped).

## Fix Instructions

- If no test files exist at all, report the gap. Do not generate stub test files — meaningful tests require domain knowledge.
- If tests fail to compile, report the compilation errors.

## Variations

- Test frameworks vary: standard `testing`, ginkgo/gomega, testify. All are acceptable.
- Test file location alongside source files or in separate `*_test` packages are both acceptable.
- Integration test directories (e.g., `test/integration/`, `int/`) are separate concerns and not covered by this spec.

## Notes

This spec checks for the existence and compilability of tests, not their quality or coverage. Coverage thresholds are managed by the codecov spec.
