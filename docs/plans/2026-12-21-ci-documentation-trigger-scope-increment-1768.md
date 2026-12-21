# Increment 1768 — CI documentation trigger scope

## Goal
Reduce redundant full CI runs caused by documentation-only commits without weakening validation of executable code or test inputs.

## Changes
- Remove docs/plans/**, DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, DEVELOPMENT_LOG.md, and README.md from push and pull_request path filters.
- Keep **/*.go, go.mod, go.sum, .github/workflows/**, and testdata/postscript/** covered.
- Preserve workflow_dispatch for explicit manual validation.

## Validation
- [ ] GitHub accepts the workflow configuration.
- [ ] A Go-source/workflow/test-corpus change triggers CI.
- [ ] A documentation-only change does not trigger CI.
- [ ] Monitor pre-existing queued runs and remediate any completed failures.
