# Increment 2274 — Isolate nested array-view access restrictions

## Goal
Fix the reported `TestManagedArrayNestedViewAloadAstoreFailuresPreserveOperandsAndSharedAccess` failures without changing shared element-storage behavior.

## Plan and status
- [x] Trace the five failing subtests to `object.Array.Slice`: nested views reused the same `accessState` pointer as their parent and independent observer.
- [x] Preserve shared backing elements while giving each new slice view its own access state initialized from the parent's current effective access.
- [x] Keep restrictions monotonic within each view; a child inherits an already-restricted parent state but later restrictions do not leak to sibling/parent views.
- [x] Reuse the existing grouped regression in `vm/vm_test.go`; do not add a test file.
- [ ] Run focused `go test ./vm -run TestManagedArrayNestedViewAloadAstoreFailuresPreserveOperandsAndSharedAccess -count=1 -v`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and record the local result.
- [x] Ignore CI results as requested.

## Implementation
`object/composite.go`: `Array.Slice` now creates a fresh `accessState` initialized from `a.Access()`, while retaining the capacity-limited slice over the same element backing array.

## Commit
- Source: `cde6f6681e24ebd8fb399aaa54d61a28f9b6f020`
- Runtime tests: pending; this GitHub-connected environment does not provide a local Go test workspace.
