# Increment 3671 — extend 100% statement coverage gate to every language package

Date: 2026-12-25
Target branch: `main`
Base revision: `133d5076be29454b91ffb6c08b1f9db15c219575`

## Objective

The project has four implementation packages: Lexer, Object, Parser, and VM. The previous coverage gate measured only Lexer and Parser, which left Object and VM outside the explicit 100.0% statement-coverage acceptance gate. Extend the existing script so language coverage is measured consistently across all four packages.

## Changes

- [x] Extend `coverage.sh` to independently run coverage for `./lexer`, `./object`, `./parser`, and `./vm`.
- [x] Preserve uncached execution (`-count=1`), exact 100.0% threshold, per-function diagnostics, and uncovered source-block reporting.
- [x] Keep tests in the existing module test files; no new test file is introduced.
- [ ] Run `sh -n coverage.sh` on the changed revision.
- [ ] Run `./coverage.sh` in a Go-enabled checkout and record actual percentages and uncovered ranges for each package.
- [ ] Add focused tests in the existing package test files for measured uncovered statements.
- [ ] Re-run `go test ./... -json -timeout=300s` after test changes; ignore CI results.

## Acceptance criteria

- Each of the four implementation packages reports exactly 100.0% statement coverage.
- The complete uncached repository test suite passes.
- Coverage figures come only from actual `go test -coverprofile` and `go tool cover -func` output.
- No CI result is used as evidence.
- No unnecessary test files are added.

## Status

**GATE EXPANDED / MEASUREMENT PENDING / 70%.** The user reports the ordinary full Go suite passes at this checkpoint. This does not establish any package's statement-coverage percentage. Next work must be driven by the four-package `./coverage.sh` report; do not invent coverage values or speculative tests.
