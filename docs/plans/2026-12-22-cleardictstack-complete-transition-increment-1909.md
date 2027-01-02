# Increment 1909 — Require cleardictstack to remove every temporary scope

## Goal
Ensure the VM accepts only the complete dictionary-stack transition defined by cleardictstack: preserve the permanent dictionary prefix and remove all temporary dictionaries in one operation.

## Findings
- The previous integrity check accepted any shortened prefix of the pre-call dictionary stack, provided it retained the permanent base.
- That allowed a malformed or replaced cleardictstack implementation to remove only some temporary scopes and still pass validation.

## Implementation
- [x] Require the resulting depth to equal the permanent dictionary depth exactly.
- [x] Verify every permanent dictionary entry retains its original identity and position.
- [x] Add `TestExecuteRejectsPartialClearDictStackTransition` to the existing `vm/vm_test.go`.
- [x] Verify rejection restores all caller-owned scopes and releases execution resources.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Implementation: 100%.
- Validation: pending; no local test execution is claimed.
- Production fix commit: `30518c303a51fa4d94d9e3b0d96a65e02d9df2aa`.
- Regression test commit: `2f8f42ce9cfdc950a2cae476a9c3db922e378444`.
