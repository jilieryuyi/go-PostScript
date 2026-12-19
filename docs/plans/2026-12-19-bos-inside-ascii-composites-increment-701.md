# Increment 701 — BOS expansion inside each ASCII composite kind

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Add a bounded property test for the mixed boundary between ASCII Array/Procedure/Dictionary parsing and BinaryObjectSequence expansion. Existing tests cover BOS nesting in selected containers and ASCII mixed-kind nesting separately; this increment systematically crosses all three enclosing container kinds with BOS array expansion and verifies that the BOS wrapper's executable attribute remains local.

## Planned work
- [ ] Archive this plan before implementation.
- [ ] Add one bounded fuzz target to existing `parser/parser_test.go`; selectors choose enclosing ASCII kind and BOS array executable bit.
- [ ] Place a BOS token containing one array-reference root and one integer record inside the selected ASCII composite.
- [ ] Assert outer node kind/executable attribute, BOS wrapper kind/executable attribute, nested array executable attribute, and integer leaf payload.
- [ ] Assert source spans, following top-level operand preservation, final parser cursor, and depth restoration.
- [ ] Keep tests in the existing Parser test file; no new test file and no production changes unless a reproducible defect appears.
- [ ] Update plan/status/log incrementally; mark implementation and validation separately.
- [ ] Run gofmt, Go tests, fuzz, race, vet, and coverage only in an available Go environment; do not claim unexecuted checks passed.

## Scope
Only the cross-product of the three ASCII composite kinds and BOS array expansion is in scope. Do not duplicate existing generic mixed-composite nesting, BOS depth/cycle, dictionary rollback, or BOS source-decoder tests.
