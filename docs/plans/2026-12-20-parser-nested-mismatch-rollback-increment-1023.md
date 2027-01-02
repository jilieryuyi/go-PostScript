# Increment 1023 — Nested mismatch rollback and cached failure

Date: 2026-12-20
Branch: `main`
Base: `d0fa65d6c283ee776a0e583d658bc942cc7711a4`

## Goal
Strengthen the nested delimiter ownership test so every mixed-newline mismatch also verifies complete parser rollback and stable cached failure on repeated Parse calls.

## Scope
- Extend `TestNestedDelimiterOwnershipAcrossCompositeLevels` in `parser/parser_test.go`.
- Assert Parse failure leaves cursor at the first token, nesting depth zero, and current token unchanged.
- Call Parse again and assert it returns the identical cached error without mutating state.
- Keep exact offending closer diagnostic and source position assertions.
- No new test file and no production change unless a regression is demonstrated.

## Checklist
- [x] Inspect main, parser rollback implementation, existing nested delimiter tests, and prior CI state.
- [x] Archive plan before implementation.
- [x] Add rollback and repeated-Parse assertions to the existing test.
- [ ] Run gofmt and focused/full tests where execution is available; no unsupported pass claims.
- [x] Inspect CI: CI for test commit `5ec66ba5710c781af49ed8bcaf26445eeb6477ec`: Go CI #3089 (`50513069173`) is pending with zero jobs allocated; Runner Diagnostic #2703 (`50513069142`) is queued. Combined status has no entries. No executable test output is available; no pass is claimed.
- [x] Update development plan, status, and this plan.
