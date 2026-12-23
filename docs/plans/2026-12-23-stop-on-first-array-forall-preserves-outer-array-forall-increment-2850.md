# Increment 2850 — Stop on first Array Forall element preserves outer Array Forall

## Goal
Cover the first-element Stop variant for the Array Forall / Array Forall nesting pair. The outer Array Forall must resume its next element after the inner Array Forall is interrupted on its first element and the surrounding `stopped` handles the interruption.

## Scope
- Reuse the existing `vm/vm_test.go`; do not create a new test file.
- Do not change production code unless the regression demonstrates a concrete defect.
- Ignore CI results.

## Acceptance
- [x] Add a two-element outer Array Forall and a two-element inner Array Forall.
- [x] Trigger Stop on the first inner array element in each outer iteration.
- [x] Assert both outer elements are processed, with the inner first element, stopped=true, and continuation marker 95.
- [x] Assert exact operand stack contents, empty execution stack, cleared execution backing slots, and restored context execution stack.
- [x] Keep tests consolidated; no production change and no new test file.
- [ ] Receive user confirmation that `go test ./... -count=1 -v -timeout 300s` passes; do not rerun it preemptively.
- Status: implementation and static review complete; runtime verification pending (about 90%).
