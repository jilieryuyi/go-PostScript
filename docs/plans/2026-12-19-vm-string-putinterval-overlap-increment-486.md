# Increment 486 — VM String putinterval overlap and failure atomicity

## Goal
Verify PostScript string `putinterval` semantics for overlapping shared-storage views and failed writes.

## Scope
- Extend the existing `vm/vm_test.go`; do not create a new test file.
- Cover forward and backward overlap over a shared String backing store.
- Use ReadOnly source views to ensure source access is independent from destination write permission.
- Verify successful operand consumption and failure atomicity for a ReadOnly destination.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect `operatorPutInterval` String handling and existing tests.
- [x] Confirm source bytes are detached before destination mutation and range validation precedes writes.
- [x] Archive this incremental plan.
- [x] Add grouped overlap and ReadOnly-destination atomicity tests to `vm/vm_test.go`.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; execution remains unverified through the current GitHub connection.
- [x] Inspect CI for this increment and record its actual conclusion.
- No workflow run for commit cb3a0e666d387fe50ef643012cd1c5f96964febe is visible in the latest Actions listing; the latest visible Go CI remains Run #2217 for the previous commit and failed. New-increment CI status is therefore unavailable, not passed.

## Test organization
Keep all VM String operator coverage in the existing `vm/vm_test.go` module test file.

## Validation policy
Never mark tests passed without an actual execution result. CI failures are recorded but do not block unrelated development.

## Delivery correction
The initial documentation commit did not include the large vm/vm_test.go blob as intended. This was detected by fetching the committed file and checking for the test symbols. The tests were then applied directly to the existing file in follow-up commit 3f6a72e0ce12305b7d1f972680869a9f9f5a6f96. The test additions are now present on main.
