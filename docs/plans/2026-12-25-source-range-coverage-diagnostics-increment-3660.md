# Increment 3660 — source-range coverage diagnostics

## Goal
Make a failing Lexer / Parser statement-coverage run actionable at source-line granularity.

## Changes
- Keep the independent 100.0% Lexer and Parser package gates.
- Retain the per-function `go tool cover -func` failure report.
- Parse zero-count records from the package coverprofile and print each uncovered source block as `file:startLine-endLine`.
- Successful runs remain concise.

## Validation
- User reported `go test ./... -json -timeout=300s` passed after this increment; the Go suite is accepted as passing.
- This does not execute `sh -n coverage.sh`, validate the AWK profile parser, or produce Lexer / Parser coverprofiles.
- Pending: `sh -n coverage.sh` and `./coverage.sh` on a Go-enabled runner.
- CI ignored.

## Status
IMPLEMENTED / GO TESTS VERIFIED / COVERAGE VALIDATION PENDING / 90%.
