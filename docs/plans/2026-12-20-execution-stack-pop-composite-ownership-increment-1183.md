# Increment 1183 — ExecutionStack.Pop composite-object ownership

- Branch: `main`
- Status: In progress
- Goal: strengthen the Pop cleanup regression so it proves both sides of the ownership contract: the returned object retains its composite payload, while the vacated backing-array slot releases its references.
- [x] Recheck latest main commit and Increment 1182 CI run.
- [x] Inspect `ExecutionStack.Pop`: it copies the object value, zeroes the backing slot, then truncates the slice.
- [x] Confirm VM tests remain consolidated in `vm/vm_test.go`.
- [x] Archive this incremental plan before implementation.
- [ ] Extend the existing execution-stack reference-release test with a composite object containing Identity and Children.
- [ ] Assert Pop returns the intact composite value and all backing-capacity slots are zero.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...` where an executable checkout is available.
- [ ] Recheck CI run `50547917639` and inspect jobs/logs when available; track the new commit's run separately.
- [ ] Update the plan, development plan, status, and log with exact evidence.

## Scope and organization
Test-only ownership regression in the existing `vm/vm_test.go` execution-stack batch/reference-release test. Do not create another test file. Do not change production code unless the regression exposes a real defect.

## Completion criteria
A popped composite object remains fully usable through the returned value, but the backing array no longer retains its Identity or Children references. Runtime and CI validation are reported independently and accurately.