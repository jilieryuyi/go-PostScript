# Increment 1041 — Empty Resolver results and name-attribute consistency

Date: 2026-12-20
Branch: `main`

## Goal
Lock down the semantics of a successful Resolver hit whose canonical name is the empty string. Ensure ordinary encoded-name tokens and BOS Type 3/Type 6 objects retain their distinct PostScript name kinds and executable/literal attributes.

## Scope
- Exercise Resolver returning `("", true)` for executable and literal ordinary `EncodedName` tokens.
- Exercise the same result for BOS Type 3 executable/literal names and Type 6 immediately-evaluated names.
- Assert token kind, text, value, and AST executable flag; preserve Type 6's non-executable AST attribute.
- Add tests to existing `parser/parser_test.go`; no new test file and no production change unless a regression demonstrates one.
- Update plan/status and inspect CI; report unexecuted checks honestly.

## Checklist
- [x] Inspect existing ordinary-token and BOS resolver paths and prior miss/attribute coverage.
- [x] Archive this plan before implementation.
- [ ] Add grouped empty-name Resolver-hit regression tests to existing `parser/parser_test.go`.
- [ ] Confirm ordinary and BOS Type 3 executable/literal attributes, plus Type 6 immediate-name semantics.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [ ] Inspect CI jobs/logs and record actual status.
