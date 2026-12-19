# Increment 702 — BOS failure rollback across ASCII composite kinds

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Exercise the failure boundary where a BOS token appears inside an ASCII Array, Procedure, or Dictionary and its referenced object record is unsupported. Verify the error propagates without leaking cursor/depth state and that the parser's one-shot Parse cache returns the same failure on repeated calls.

## Planned work
- [ ] Archive this plan before implementation.
- [ ] Add one bounded fuzz target to existing `parser/parser_test.go`; selectors cover the three ASCII enclosing kinds and a nested-vs-direct container layout.
- [ ] Construct a BOS sequence with one declared Array root referencing an unsupported object record so the lexer-token-level parser reaches a deterministic materialization error.
- [ ] Assert positioned SyntaxError, exact error message, nil Program, full cursor rollback to the parser's entry position, and depth restoration.
- [ ] Call Parse again and assert the cached error/result identity and unchanged parser state.
- [ ] Verify a separate valid token after the failing container cannot be consumed as a side effect.
- [ ] Keep tests in the existing Parser test file; no new test file and no production changes unless a reproducible defect appears.
- [ ] Update plan/status/log incrementally; track implementation and validation separately.
- [ ] Run gofmt, focused/full tests, fuzzing, race, vet, and coverage only in an available Go environment; do not claim unexecuted checks passed.

## Scope
This increment focuses only on the BOS materialization-error rollback and Parse cache boundary across ASCII enclosing kinds. It does not duplicate generic composite rollback, malformed BOS metadata, or successful BOS nesting coverage.
