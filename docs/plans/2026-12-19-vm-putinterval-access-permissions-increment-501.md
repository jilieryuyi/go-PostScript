# Increment 501 — putinterval access permissions

## Goal
Specify and test read/write permission requirements independently for Array and String source and destination composites.

## Scope
- ReadOnly source is readable and may be copied.
- ExecuteOnly and NoAccess sources are rejected.
- ReadOnly, ExecuteOnly, and NoAccess destinations are rejected as non-writable.
- Verify destination backing storage through a separately retained writable alias where restricted access prevents direct reads.
- Verify all failed operations preserve their operands.
- Reuse vm/vm_test.go only.

## Checklist
- [x] Inspect composite access semantics and putinterval runtime accessors.
- [x] Add Array source and destination permission cases.
- [x] Add String source and destination permission cases.
- [x] Verify stack preservation and destination backing storage.
- [ ] Run gofmt and focused go test ./vm.
- [ ] Run go test ./....
- [x] Inspect CI and record outcome.

## Validation policy
Source requires read access; destination requires write access. Permission failures must not consume operands or mutate backing storage. CI failures do not block subsequent increments.

## CI follow-up
- Go CI Run `50411796415` and Runner Diagnostic Run `50411796420` both failed for test commit `2d77f52136cd8df28f4bc3a3d3e1e63d1027aeeb`.
- Both jobs returned `steps=null`; both log downloads returned `BlobNotFound`. Root cause is unavailable.
- Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed; no pass is claimed.
