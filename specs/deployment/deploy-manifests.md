---
name: deploy-manifests
description: Operator repos must have a deploy/ directory with Kubernetes manifests
governs:
  - deploy/
detection:
  requires_all:
    - file_exists: boilerplate/update.cfg
    - file_exists: deploy
tier: presence
---

# Deployment Manifests

## Requirements

Boilerplate-consumer operator repos must have a `deploy/` directory:

1. The `deploy/` directory must exist.
2. It must contain at least one Kubernetes manifest YAML file.

## Fix Instructions

- If `deploy/` is missing, report the issue. Deployment manifests are highly operator-specific and should not be generated automatically.
- If `deploy/` exists but is empty, report the issue.

## Variations

- Manifest naming conventions vary across repos. Common patterns include:
  - Simple names: `operator.yaml`, `role.yaml`, `crds/`
  - Numeric prefixes: `01_role.yaml`, `03_role_binding.yaml`, `04_operator.yaml`
  - Typed prefixes: `02_operator.ClusterRole.yaml`
  All patterns are acceptable.
- Some repos have additional deployment directories (`hack/pko/`, `config/package/`) for PKO or other deployment models. These are separate from `deploy/` and not governed by this spec.

## Notes

This spec checks for presence of deployment manifests only. Manifest content validation (correct RBAC, correct image references) is out of scope.
