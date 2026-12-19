# Increment 699 — Homogeneous-number-array bounded payload fuzzing

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Add property-style coverage for the parser's HomogeneousNumberArray branch. Keep the fuzz target in the existing Parser test file and bound generated input size so fuzz cases remain deterministic and cheap.

## Planned work
- [ ] Archive this plan before implementation.
- [ ] Add a bounded fuzz target to `parser/parser_test.go` that derives arrays containing supported int64/float64 values and unsupported payload types from fuzz bytes.
- [ ] Assert accepted arrays produce exactly one literal ArrayNode with the expected ordered AtomNode values, kinds, and source positions.
- [ ] Assert rejected arrays return a positioned SyntaxError and no partial Program; repeated Parse calls must return the same cached error.
- [ ] Include depth-limit cases and verify parser depth is not leaked.
- [ ] Avoid duplicating the existing table-driven malformed-payload, empty-array, and ASCII-depth tests.
- [ ] Update plan/status/log incrementally and mark implementation/validation independently.
- [ ] Run gofmt and Go tests/fuzz/race/vet/coverage only where an executable Go environment is available; do not claim unexecuted checks passed.

## Test organization
Keep all Parser tests in `parser/parser_test.go`; no new test file and no production change unless a reproducible defect is found.
