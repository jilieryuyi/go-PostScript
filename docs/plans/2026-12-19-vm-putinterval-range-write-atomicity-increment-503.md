# Increment 503 — putinterval range-write atomicity

## Goal
Replace per-element managed composite writes with validated bulk range operations, reducing partial-update exposure and centralizing access/bounds checks.

## Checklist
- [x] Inspect current Array/String range validation and per-element mutation.
- [x] Add managed Array.PutRange with permission and bounds validation before one copy.
- [x] Add managed String.PutRange with permission and bounds validation before one copy.
- [x] Route managed putinterval writes through the bulk methods; retain snapshot semantics.
- [x] Add regression tests for range writes, invalid ranges, and restricted access.
- [x] Verify inline Array remains a single copy after validation.
- [ ] Run gofmt, go test ./object, go test ./vm, and go test ./....
- [x] Inspect CI and record outcome.

## Semantics
The bulk methods validate the complete range and access mode before modifying storage. The VM snapshots the source before invoking the destination range write, preserving overlapping-view behavior. This is operation-level validation atomicity; the object model does not claim concurrent goroutine safety.

## Validation
Only executed test commands may be marked passed. CI failures do not block subsequent increments.

## CI and local validation
- Go CI Run `50412247118` failed; Runner Diagnostic Run `50412246652` also failed. Both jobs returned `steps=null`, and log downloads returned `BlobNotFound`; root cause remains unknown.
- A local clone could not be obtained because the environment could not resolve `github.com`. Therefore gofmt and Go test commands were not run; no test pass is claimed.
