# Increment 2016 — Integer copy zero-count semantics

## Scope
Pin down the zero-count behavior of the integer-count `copy` operator.

## Cases
- A zero count with existing operands consumes only the count and preserves every earlier operand, including reference-backed values.
- A zero count as the only operand succeeds and leaves the operand stack empty.

## Acceptance criteria
- Both cases succeed without stack underflow or mutation of pre-existing operands.
- The test compares the complete remaining stack against the pre-operation snapshot.
- Tests remain grouped in `vm/vm_test.go`; no new test file.
- No production change unless a regression test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Regression test committed; validation pending. Local Go execution is unavailable in this workflow.
