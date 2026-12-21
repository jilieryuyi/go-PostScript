# Increment 1551 — array copy view and access boundaries

- Branch: `main`
- Status: **PLANNED**
- Scope: array-to-array `copy` behavior.

## Work
- [ ] Verify overlapping array views in both directions use source snapshots.
- [ ] Verify read-only, execute-only and no-access destinations fail without changing stack or destination.
- [ ] Verify unreadable sources, undersized destinations and malformed array payloads fail atomically.
- [ ] Verify empty-array and composite-element identity behavior.
- [ ] Keep tests in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on final main SHA and repair failures.

## Conformance focus
Array copy writes source elements into the beginning of the destination, returns the destination array, and leaves the source unchanged. Any invalid source/destination must fail before changing either operand stack or destination contents.
