# Increment 503 — putinterval range-write atomicity

## Goal
Replace per-element managed composite writes with validated bulk range operations, reducing partial-update exposure and centralizing access/bounds checks.

## Checklist
- [x] Inspect current Array/String range validation and per-element mutation.
- [ ] Add managed Array.PutRange with permission and bounds validation before one copy.
- [ ] Add managed String.PutRange with permission and bounds validation before one copy.
- [ ] Route managed putinterval writes through the bulk methods; retain snapshot semantics.
- [ ] Add regression tests for range writes, invalid ranges, and restricted access.
- [ ] Verify inline Array remains a single copy after validation.
- [ ] Run gofmt, go test ./object, go test ./vm, and go test ./....
- [ ] Inspect CI and record outcome.

## Semantics
The bulk methods validate the complete range and access mode before modifying storage. The VM snapshots the source before invoking the destination range write, preserving overlapping-view behavior. This is operation-level validation atomicity; the object model does not claim concurrent goroutine safety.

## Validation
Only executed test commands may be marked passed. CI failures do not block subsequent increments.
