# Increment 700 — BOS declared-root and referenced-tail isolation fuzzing

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Add a focused property test for the interaction between the BinaryObjectSequence declared top-level root count, array references into the object-table tail, and malformed records that are present but unreachable. Existing table-driven tests cover these behaviors independently; this increment checks their composition.

## Planned work
- [ ] Archive this plan before implementation.
- [ ] Add a bounded fuzz target to the existing `parser/parser_test.go`; cap generated input and object-table size.
- [ ] Generate a single declared array root whose valid reference range may extend beyond the declared root prefix.
- [ ] Place an unsupported object record after the referenced range and assert it remains ignored.
- [ ] Assert materialized children preserve order, values, and shared BOS source span.
- [ ] Generate invalid offset/length boundaries and assert positioned SyntaxError, nil partial Program, and unchanged parser cursor when calling parseObject directly.
- [ ] Keep all tests in the existing Parser test file; no new test file and no production changes unless a reproducible defect appears.
- [ ] Update plan/status/log incrementally; distinguish implementation from validation.
- [ ] Run gofmt, Go tests, fuzz, race, vet, and coverage only in a runnable Go environment; do not claim unexecuted checks passed.

## Scope
This increment is specifically the interaction of declared roots and referenced object-table tails. Do not duplicate existing cycle, depth, generic invalid-payload, or simple top-level-count tests.
