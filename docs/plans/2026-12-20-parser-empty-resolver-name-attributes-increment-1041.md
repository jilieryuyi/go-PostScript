# Increment 1041 — Empty Resolver results and name-attribute consistency

Date: 2026-12-20
Implementation commit: `c21051d1d8027aa04af960dccf7af1c0cc0a7364` (grouped Resolver-hit regression tests)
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
- [x] Add grouped `("", true)` Resolver-hit regression subtests for ordinary EncodedName tokens and BOS Type 3/Type 6 objects to existing `parser/parser_test.go`; no new test file.
- [x] Assert token kind, empty text/value, and AST Executable flag for ordinary executable/literal names, BOS Type 3 executable/literal names, and Type 6 immediately-evaluated names.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `c21051d1d8027aa04af960dccf7af1c0cc0a7364`: Go CI #3124 (`50517486112`) is pending with zero jobs allocated; Runner Diagnostic #2738 (`50517486214`) has one validation job queued without steps/logs.
