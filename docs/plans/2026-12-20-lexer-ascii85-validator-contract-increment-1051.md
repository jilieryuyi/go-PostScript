# Increment 1051 — ASCII85 validator branch contract tests

Date: 2026-12-20
Branch: `main`
Base: `ab3c2984156da3ed9a792f19b5c44a692c563b3c`

## Goal

Make the ASCII85 validator's accepted/rejected payload contract explicit with a compact table-driven unit test, while retaining the existing end-to-end Lexer tests for scanner behavior and diagnostics.

## Checklist

- [x] Archive this plan before implementation.
- [x] Add direct table-driven tests for every validator outcome: valid empty/full/partial tuples, zero shorthand at tuple boundary, zero shorthand inside a tuple, invalid low/high alphabet bytes, full-tuple overflow, one-digit suffix, and partial-tuple overflow.
- [x] Assert stable validator error categories/messages with substring checks.
- [ ] Keep all cases in the existing `lexer/lexer_test.go`; do not add a test file or duplicate scanner integration coverage.
- [x] Inspect Go CI #3145 and Runner Diagnostic #2759: both still have no allocated Go test job; Runner Diagnostic #2759 remains queued with no steps/logs. The latest test commit has no associated workflow run or combined status yet.
- [ ] Run focused/full tests, race, fuzz, vet, formatting, and Lexer/Parser coverage via CI; no local test execution is available.
- [x] Update the plan, development plan, status, and log with implementation commits and the current pending CI state.

## Guardrails

- No production-code change unless the tests expose a real validator defect.
- Preserve PostScript ASCII85 rules; do not accept btoa-only shorthand.
- Keep scanner-level end-to-end tests in place.
- Do not claim 100% coverage without a fresh CI coverage report.
