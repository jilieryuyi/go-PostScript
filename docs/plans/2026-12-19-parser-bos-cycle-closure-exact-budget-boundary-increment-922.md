# Increment 922 — exact materialization budget boundary for cycle closures

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Exercise the exact global materialization-budget boundary for a self-referential BOS array. The array node and its cycle-closing child must each consume one unit.

## Design
- Use a two-record BOS sequence: one array references itself.
- Invoke the existing budget-aware materializer with counters initialized immediately below the global limit.
- Case A: two slots remain; root and cycle closure must both materialize and consume the budget exactly.
- Case B: one slot remains; root materializes but the cycle-closing child must fail with the materialization-limit SyntaxError.
- Verify path-map cleanup after both success and failure.

## Acceptance
- [x] Archived plan before implementation.
- [x] Added `TestBinaryObjectCycleClosureConsumesExactMaterializationBudgetBoundary` to existing `parser/parser_test.go`.
- [x] Asserted exact-boundary success counts both the root and cycle-closing node.
- [x] Asserted one remaining slot rejects the cycle closure and leaves the counter at the limit.
- [ ] Assert cycle path is empty after both outcomes.
- [x] No production change and no additional test file.
- [x] No push workflow runs were associated with test commit `136b012fe212c79b47ca49b5d1152eeb6353359c` at lookup time.
- [ ] Local gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no pass or coverage percentage is claimed.

## Validation
- Run gofmt, focused Parser tests, go test ./..., race, vet, and coverage when a Go runtime is available.
- Otherwise explicitly record unexecuted checks and make no passing-test or coverage claims.
