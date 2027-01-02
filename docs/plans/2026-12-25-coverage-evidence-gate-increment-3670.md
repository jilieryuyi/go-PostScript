# Increment 3670 — Lexer / Parser 100% coverage evidence gate

Date: 2026-12-25
Target: `main`
Base revision: `c7cfa5c681533ead8a75c2570ab986847ad58cfb`

## Goal

Turn the repository's existing independent Lexer and Parser 100.0% statement-coverage gate into actionable, source-backed coverage work. The user prioritizes language coverage and requires CI results to be ignored.

## Current evidence

- [x] User reports `go test ./... -json -timeout=300s` passed for the current work checkpoint.
- [x] Confirmed `coverage.sh` runs uncached full-suite tests and independently measures `./lexer` and `./parser`.
- [x] Confirmed the gate requires exactly `100.0%` statement coverage for both packages and prints functions/source ranges when a package misses the threshold.
- [x] Confirmed tests remain consolidated in `lexer/lexer_test.go` and `parser/parser_test.go`; no new test file is warranted.
- [x] Confirmed `main` currently points to `c7cfa5c681533ead8a75c2570ab986847ad58cfb`.
- [ ] Obtain actual output from `./coverage.sh` on a Go-enabled checkout.
- [ ] Add focused tests only for the reported uncovered source blocks, in the existing module test files.
- [ ] Re-run the relevant package coverage gate and the full test suite; record user-reported results. Ignore all CI outcomes.

## Acceptance criteria

1. Lexer statement coverage is exactly 100.0%.
2. Parser statement coverage is exactly 100.0%.
3. Full `go test ./... -json -timeout=300s` passes.
4. Any added tests are grouped with their module's existing tests; no proliferation of test files.
5. No coverage percentage is inferred from test success, source inspection, CI, or seed-corpus execution.

## Status

**BLOCKED ON MEASUREMENT / 80%.** The full Go test suite is reported passing, but no local execution environment is available in this workflow to run `./coverage.sh`. Until its function and source-block diagnostics are available, changing production code or guessing additional tests would be speculative. The next actionable input is the command's output from the exact current `main` revision.
