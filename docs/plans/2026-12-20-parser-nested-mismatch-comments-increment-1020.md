# Increment 1020 — Nested mismatched closers after comments

Date: 2026-12-20
Branch: `main`
Base: `6eafe09ecc2b9fafa8beee378a51563e4ef3e1f6`

## Goal
Verify that comments and mixed line endings do not change delimiter ownership: the first mismatched closer inside the innermost nested composite must be reported at that closer, and Parse must fully roll back and cache the failure.

## Scope
- Extend the existing `TestParseNestedFirstMismatchedCloserWinsAndRollsBack` table in `parser/parser_test.go`.
- Add Array/Procedure/Dictionary innermost mismatch cases after CRLF/CR/LF-terminated comments.
- Reuse existing assertions for exact offending-token position, error wording, rollback, and cached repeated Parse.
- No new test file and no production change unless a concrete regression appears.

## Checklist
- [x] Inspect current main, existing nested mismatch/rollback coverage, and Increment 1019 CI state.
- [x] Archive plan before implementation.
- [ ] Add mixed-newline comment cases to the existing nested mismatch table.
- [ ] Run gofmt, focused/full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [ ] Inspect CI for the test commit and record exact workflow/job state.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this plan.

## Guardrails
- Preserve current mismatch diagnostics and parser semantics.
- The reported position must be the first mismatched closer, not the preceding comment or newline.
- Keep same-module tests grouped in `parser/parser_test.go`.
