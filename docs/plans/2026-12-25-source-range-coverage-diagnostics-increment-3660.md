# Increment 3660 — source-range coverage diagnostics

## Goal
Make a failing Lexer / Parser statement-coverage run actionable at source-line granularity.

## Changes
- Keep the independent 100.0% Lexer and Parser package gates.
- Retain the per-function `go tool cover -func` failure report.
- Parse zero-count records from the package coverprofile and print each uncovered source block as `file:startLine-endLine`.
- Successful runs remain concise.

## Validation
- The user's reported `go test ./... -json -timeout=300s` result applies to the repository before this shell-only change.
- No shell syntax check, profile parser fixture, or Go coverage run was executed in this environment.
- Pending: `sh -n coverage.sh` and `./coverage.sh` on a Go-enabled runner.
- CI ignored.

## Status
IMPLEMENTED / VALIDATION PENDING / 90%.
