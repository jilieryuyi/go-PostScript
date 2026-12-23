# Increment 2849 — Stop on first Array Forall element preserves outer Dictionary Forall

## Goal
Cover the first-element Stop cross-product where an inner Array Forall is nested inside an outer Dictionary Forall. The first array element triggers Stop immediately; after `stopped` handles the interruption, the outer dictionary iteration must continue to its next entry.

## Scope
- Reuse the existing `vm/vm_test.go`; do not create a new test file.
- Do not change production code unless the regression demonstrates a concrete defect.
- Ignore CI results as requested.

## Acceptance
- [x] Add a two-entry outer Dictionary Forall regression with an inner two-element Array Forall.
- [x] Trigger Stop on the first inner array element, before the second element is visited.
- [x] Assert both outer dictionary entries are processed, including key/value pairs, first inner element, stopped=true, and a continuation marker.
- [x] Assert exact operand stack contents, empty execution stack, cleared execution backing slots, and restored context execution stack.
- [ ] Receive user confirmation that `go test ./... -count=1 -v -timeout 300s` passes; do not rerun it preemptively.
- [x] Keep tests consolidated; no production change and no new test file.
- Status: implementation and static review complete; runtime verification pending (about 90%).
