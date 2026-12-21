# Increment 1980 — String copy destination access precedence

## Findings
- Array `copy` rejects a non-writable destination before reading source contents.
- String `copy` previously read the source before checking destination write access, producing inconsistent error precedence for a ReadOnly destination and ExecuteOnly source.
- String destination length is metadata and remains checked after the source snapshot.

## Changes
- Move the String destination write-access check immediately after destination payload validation and before source payload/read validation.
- Add a focused regression with a ReadOnly destination and ExecuteOnly source.
- Assert the destination write-access error wins, and both operand stack and destination bytes remain unchanged.
- Keep the regression in vm/vm_test.go; no new test file.

## Progress
- [x] Audit string and array copy permission-check ordering.
- [x] Align String copy destination permission precedence with Array copy.
- [x] Add failure-atomicity and error-precedence regression.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.

## Validation
- Source and regression changes committed; local Go test execution unavailable.
- Actions run #5422 and earlier runs remain queued at last inspection; queued is not passing.
