# Increment 373 — Dictionary mixed composite cycle CopyFrom retry

## Goal
Exercise a cycle that crosses Dictionary, Procedure, and Array objects while CopyFrom first fails at capacity and then succeeds after a destination-only key is removed.

## Checklist
- [x] Inspect existing three-dictionary cycles, mixed Array/Procedure cycles, and cyclic CopyFrom capacity tests.
- [x] Add one grouped regression test to object/object_test.go; no new test file.
- [x] Construct root -> Procedure -> Array -> second Dictionary -> third Dictionary -> root.
- [x] Verify over-capacity CopyFrom preserves destination entries/backing storage and all cycle-node sizes.
- [x] Delete a destination-only key and retry at exact capacity.
- [x] Traverse the copied composite path and verify every reference retains its expected identity.
- [x] Mutate through the destination path and verify visibility at the shared cycle node.
- [x] Remove destination and cycle edges independently and verify source graph remains intact until explicit edge deletion.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified.
- [x] Go CI run 50379019415 and Runner Diagnostic run 50379019522 failed before executing steps; both job step lists are empty. Classified as runner infrastructure failure, non-blocking.

## Scope
Test-only increment. No production implementation changes. CI runner infrastructure failures are non-blocking; do not report unexecuted tests as passing.
