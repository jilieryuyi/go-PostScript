# Increment 481 — Bound Array and String Slice capacity

## Goal
Constrain Slice capacity as well as length so append operations cannot write beyond the view's visible end into adjacent shared storage.

## Changes
- Array.Slice now uses a full slice expression: a.values[start:end:end].
- String.Slice now uses a full slice expression: s.bytes[start:end:end].
- Added TestCompositeSliceCapacityCannotReachSiblingStorage to object/object_test.go.
- Covered append isolation and zero capacity for nested empty views.
- No new test files.

## Checklist
- [x] Inspect Slice capacity behavior and existing append/aliasing tests.
- [x] Archive this incremental plan.
- [x] Bound Array and String view capacities to their lengths.
- [x] Add paired regression tests for append isolation and empty-view capacity.
- [ ] Run gofmt, go test ./object, and go test ./...; execution remains unverified.
- [ ] Inspect CI / Runner Diagnostic.
- [ ] Update cumulative status and log with actual validation outcomes.

## Validation policy
Do not report tests passed unless actually executed. Separate local validation from CI outcomes.
