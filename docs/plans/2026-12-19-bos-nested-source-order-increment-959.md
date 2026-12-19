# BOS nested-composite source-order and reference diagnostic fixtures — Increment 959

## Evidence

CI #2521 (commit `298f917`) no longer reports the prior nested-EOF, atom payload, unknown-token cursor, or unused-local failures. Remaining Parser fuzz diagnostics identify:
- Direct `binaryObjectNode` empty-reference test expects the wrong negative-offset diagnostic; direct resolver reports `binary array reference has negative offset or length`.
- Sequence-level empty-reference and nested composite graph tests expect the direct-resolver negative message, but sequence preflight reports `binary array reference is outside sequence`.
- Nested Array/Procedure/Dictionary/Mixed composite fixtures append closing delimiters in reverse nesting order with descending offsets, overlapping the BOS span or one another.
- BOS ordinary-token interleaving fixtures reuse offsets across adjacent BOS and ordinary tokens while incrementing line numbers.
- Deep composite BOS fixture places nested BOS at the same byte offset as its enclosing opener and appends closing tokens with reverse offsets.

## Scope

- Align reference diagnostic expectations to the direct resolver vs sequence preflight validation paths.
- Correct source offsets/columns in nested composite BOS fixtures and ordinary-token interleaving.
- Correct nested BOS positions and close-token append order in the deep composite boundary fixture.
- Keep all tests in existing `parser/parser_test.go`; no production change.
- Leave the reported parser cursor rollback behavior at depth overflow for separate investigation.

## Checklist

- [x] Inspect CI #2521 and identify the remaining BOS fixture/diagnostic patterns.
- [x] Archive plan before implementation.
- [ ] Correct reference diagnostic expectations.
- [ ] Correct nested composite, interleaving, and deep BOS source positions.
- [ ] Update plan/status/log and inspect next CI.

## Acceptance

All generated BOS streams have monotonically ordered source spans; direct-resolver and sequence-preflight error assertions match their respective validation paths.
