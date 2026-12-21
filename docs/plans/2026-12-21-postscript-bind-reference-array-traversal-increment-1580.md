# Increment 1580 — bind reference-backed executable arrays

## Findings
- The object model supports both inline Children arrays and reference-backed *object.Array payloads.
- Binary object sequence conversion preserves shared/cyclic array identity in the reference-backed payload.
- bind currently traverses only inline Children, so it can skip executable names in reference-backed arrays.

## Implementation
- [x] Traverse executable reference-backed arrays using execute-readable snapshots.
- [x] Detect cycles using array pointer identity.
- [x] Stage array rewrites and commit only after the full bind traversal succeeds; reject non-writable arrays before mutation.
- [x] Add grouped tests for reference-backed binding, cycles, and failure atomicity in vm/vm_test.go.
- [ ] Verify formatting, focused/full tests, race, fuzz, vet, and hosted CI.

## Acceptance
bind traverses inline and reference-backed executable composites consistently, detects reference cycles, and leaves all arrays unchanged if any part of binding fails.


### Additional identity hardening
- [x] Use object.Identity when traversing nested procedures, covering cycles whose copied procedure values expose different child-slice starts.
- [x] Add regression coverage for a cycle formed by distinct child slices sharing one procedure identity.
