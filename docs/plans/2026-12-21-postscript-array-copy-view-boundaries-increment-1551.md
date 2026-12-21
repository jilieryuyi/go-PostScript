# Increment 1551 — array copy view and access boundaries

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Scope: array-to-array `copy` behavior.

## Work
- [x] Verified forward and backward overlapping array views copy from stable source snapshots.
- [x] Verified read-only, execute-only and no-access destinations fail atomically.
- [x] Verified unreadable sources, undersized destinations and malformed source/destination payloads fail atomically.
- [x] Verified empty-array behavior and shallow composite-element identity preservation.
- [x] Kept tests in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on final main SHA and repair failures.

## Conformance focus
Array copy writes source elements into the beginning of the destination, returns the destination array, and leaves the source unchanged. Any invalid source/destination must fail before changing either operand stack or destination contents.
