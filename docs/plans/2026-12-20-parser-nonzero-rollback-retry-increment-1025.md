# Increment 1025 — Retry diagnostics after non-zero rollback

Date: 2026-12-20
Branch: `main`
Base: `548b302ed994b7aa92f5522fb9a93b070e815a8b`

## Goal
Strengthen the caller-directed recovery matrix for all three outer composite types by checking that a retry after a non-zero rollback preserves the offending nested closer's absolute source position.

## Scope
- Extend `TestParseCompositeFailureAllowsExplicitCallerSkipAndRecovery` in `parser/parser_test.go`.
- Assert first and retried failures both report the mismatched closer token position, even though parser cursor rolls back to the outer opener after a valid prefix.
- Assert retry returns no partial node and preserves cursor, depth, and current opener before the existing explicit skip and recovery.
- Keep tests grouped; no new test file or production change unless a defect is exposed.

## Checklist
- [x] Inspect main, existing recovery matrix, and parser error position behavior.
- [x] Archive plan before implementation.
- [x] Add retry diagnostic assertions for Array, Procedure, and Dictionary outer composites.
- [ ] Run gofmt and focused/full tests where execution is available; do not claim unexecuted checks.
- [x] Inspect CI: CI for test commit `c758bba6be7e21838246919c74c89f0d5b0ab8f6`: Go CI #3091 (`50513390643`) is pending; Runner Diagnostic #2705 (`50513390333`) is queued. Combined status has no entries. No executable test output is available; no pass is claimed.
- [x] Update development plan, status, and this plan.