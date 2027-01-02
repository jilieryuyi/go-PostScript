# Increment 1282 — CI runner queue stabilization and plan reconciliation

Date: 2026-12-20
Branch: `main`

## Evidence
- Latest source/test commit: `c417ec5b5dcaefce40e0463e02b2f4a0c7a3f50c`.
- Go CI #3430 (run `50572763541`) targets that commit and remains pending with its only job queued; no job steps or logs have run.
- Follow-up documentation commit `cfa849fd1348e8bb454028089e2f7a7311b5ecde` does not match CI workflow path filters, so it did not create a new Go CI run.
- The previous BOS failures in CI #3421 were from older commit `5f92e44`. A 51-commit compare to current main confirms subsequent Lexer changes removed the premature alignment rejection and final boundary check; do not reapply that historical fix.
- Increment 1269's runtime dictionary-key normalization is present in current `vm/operator.go` for `load`, `store`, and `where`. CI validation remains outstanding.

## Tasks
- [x] Archive this plan before documentation reconciliation.
- [x] Verify the current main head and active CI run/job.
- [x] Compare historical CI #3421 Lexer failures with current main and avoid reverting later fixes.
- [x] Reconcile the stale Increment 1269 implementation checklist with current source evidence.
- [ ] Preserve CI #3430 while hosted runner allocation is pending; do not push source changes that cancel it.
- [ ] When CI starts, inspect formatting, full tests, Lexer/Parser 100% coverage, Race, all fuzz targets, and Vet.
- [ ] Repair only failures reproduced by the current run; group tests in their existing module test files.
- [ ] Resume Increment 1267 streaming execution/immediate-name design only after the CI baseline is green.

## Acceptance
- No CI state is represented as passing until completed results are observed.
- Historical failures are distinguished from current-head failures.
- Plan/status documents reflect implemented source work separately from CI validation.
