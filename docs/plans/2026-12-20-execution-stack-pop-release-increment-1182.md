# Increment 1182 — ExecutionStack.Pop releases backing-slot references

- Branch: `main`
- Status: In progress
- Goal: add a regression assertion that ordinary `ExecutionStack.Pop` clears the removed backing-array slot, preventing popped objects from being retained.
- [x] Inspect `ExecutionStack.Pop`: it zeroes the removed slot before truncating the slice.
- [x] Inspect the existing consolidated `TestExecutionStackBatchOperationsAreAtomicAndReleaseReferences`.
- [x] Archive this incremental plan before editing.
- [ ] Extend that existing test to inspect all capacity slots after successful batch items are popped.
- [ ] Assert cleared slots have the zero `object.Object` state.
- [ ] Run `gofmt`, focused VM tests, and `go test ./...` where an executable checkout is available.
- [ ] Inspect Go CI run state and available job logs/artifacts.
- [ ] Update plan, development plan, status, and log with actual validation evidence.

## Scope and organization
This is a test-only regression for an existing implementation behavior. Keep it in `vm/vm_test.go`, inside the existing execution-stack batch/reference-release test. Do not create a separate test file and do not change production code unless execution exposes a real defect.

## Completion criteria
The test proves that successful Pop operations release references in the backing array, while existing batch atomicity/order tests remain intact. Runtime and CI validation must be reported separately and accurately.