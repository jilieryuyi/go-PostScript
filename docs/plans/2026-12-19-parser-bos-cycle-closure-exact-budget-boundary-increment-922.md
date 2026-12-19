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
- [ ] Archive plan before implementation.
- [ ] Add a focused regression test to existing parser/parser_test.go.
- [ ] Assert exact-boundary success counts the cycle-closing node.
- [ ] Assert one-below-boundary failure does not increment the counter beyond the limit.
- [ ] Assert cycle path is empty after both outcomes.
- [ ] No production change and no additional test file unless a defect is demonstrated.
- [ ] Record CI and runtime validation honestly; CI failure does not block progress.

## Validation
- Run gofmt, focused Parser tests, go test ./..., race, vet, and coverage when a Go runtime is available.
- Otherwise explicitly record unexecuted checks and make no passing-test or coverage claims.
