# Increment 701 — BOS expansion inside each ASCII composite kind

Date: 2026-12-19
Branch: main
Status: Implementation complete; validation pending

## Objective
Add a bounded property test for the mixed boundary between ASCII Array/Procedure/Dictionary parsing and BinaryObjectSequence expansion. Existing tests cover BOS nesting in selected containers and ASCII mixed-kind nesting separately; this increment systematically crosses all three enclosing container kinds with BOS array expansion and verifies that the BOS wrapper's executable attribute remains local.

## Planned work
- [x] Archived this plan before implementation.
- [x] Added bounded `FuzzParserBOSExpansionInsideASCIIComposite` to existing `parser/parser_test.go`; selectors choose enclosing ASCII kind and BOS array executable bit.
- [x] Places a BOS token containing one array-reference root and one integer record inside the selected ASCII composite.
- [x] Asserts outer node kind/executable attribute, BOS wrapper kind/executable attribute, nested array executable attribute, and integer leaf payload.
- [x] Asserts source spans, following top-level operand preservation, final parser cursor, and depth restoration.
- [x] Kept the fuzz target in the existing Parser test file; no new test file or production changes.
- [x] Updated plan, status, and development log; implementation and validation are tracked separately.
- [ ] Run gofmt, Go tests, fuzz, race, vet, and coverage only in an available Go environment; do not claim unexecuted checks passed.

## Scope
Only the cross-product of the three ASCII composite kinds and BOS array expansion is in scope. Do not duplicate existing generic mixed-composite nesting, BOS depth/cycle, dictionary rollback, or BOS source-decoder tests.

## Implementation record
- Fuzz test commit: `91fb5fc930c90372797e270e70b13534a6b94225`.
- No production code changes and no additional test file.
- [ ] gofmt, focused/full tests, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.

## CI observation
- No workflow run was returned for the fuzz test commit at the time of review. No test result is inferred.
