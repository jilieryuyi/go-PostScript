# Increment 1981 — String copy length boundaries

## Findings
- String `copy` already snapshots source bytes before writing and validates destination capacity before mutation.
- Existing coverage exercised overlap and permission failures, but did not explicitly pin empty-source, exact-fit, and undersized-string destination behavior.

## Changes
- Add one grouped table-driven regression for empty source, exact-fit copy, and undersized destination.
- Successful cases assert the original destination object is returned; the failure case asserts the stack is unchanged.
- All cases assert destination bytes match the expected result, including preservation of the destination when capacity is insufficient.
- Reuse `vm/vm_test.go`; no new test file.

## Progress
- [x] Review string copy length validation and source snapshot order.
- [x] Add empty, exact-fit, and undersized destination boundary tests.
- [x] Update plan, status, log, and archived increment plan.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.

## Validation
- Changes committed to main; local Go execution was not available.
- Hosted Actions runs #5423 and earlier remain queued at last check; queued is not passing.
