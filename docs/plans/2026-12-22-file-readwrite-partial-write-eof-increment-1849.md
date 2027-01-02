# Increment 1849 — partial shared writes returning EOF

## Goal
Clarify the interaction between a writer's partial progress and an io.EOF result when reader and writer are the same endpoint.

## Changes
- Reuse the existing partialErrorSharedBuffer test double.
- Exercise a shared ReadWrite stream after its read side has observed EOF.
- Have Write append one byte and return that positive count together with io.EOF.
- Verify File.Write preserves the writer's EOF result while actual progress clears the stale read-side EOF latch and exposes the appended byte.
- Verify EOF is observed again after the appended byte is consumed.
- Reuse object/object_test.go; no production change or new test file.

## Progress
- [x] Add partial-progress-plus-io.EOF regression.
- [x] Assert write count and exact io.EOF are preserved.
- [x] Assert shared read-side EOF is cleared only because bytes were appended.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI.

Status: implementation committed; validation pending.
