# Increment 319 — Dictionary stack rollback consistency

## Goal
Verify that a combined end/cleardictstack sequence followed by an execution error restores the exact caller-owned dictionary references, clears discarded backing slots, and keeps Current/Find/Lookup consistent.

## Audit
- Existing tests cover backing-slot clearing for successful end and cleardictstack independently.
- Existing Execute rollback tests cover restoring a popped caller scope and basic interpreter reuse.
- No focused integration test combines repeated references, end, cleardictstack, a later Execute error, and post-rollback Current/Find/Lookup inspection.

## Scope
- Extend existing `vm/vm_test.go`; no new test file.
- Initialize permanent dictionaries, push the same temporary dictionary twice, and define a key in it.
- Execute `end`, `cleardictstack`, then an undefined name to force rollback.
- Assert exact stack pointer identities and backing-array contents, plus Current/Find/Lookup results.
- Then execute successful `end` + `cleardictstack` and assert temporary references are cleared and permanent lookup remains consistent.
- No production changes unless the test reveals a defect.

## Checklist
- [x] Audit existing backing-slot cleanup and Execute rollback tests.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestExecuteDictionaryStackRollbackKeepsCurrentFindLookupConsistent` to existing `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, focused VM test, and `go test ./...`; not executed in this session, so runtime validation remains unverified.
- [x] Inspect CI for test commit `bbd54dee964e06c9afe5bee2669275d0f6f123be`: Go validation and test checks were queued at initial inspection.
- [ ] Update development plan, status, and log.

## Validation
Check stack length and pointer identity, nil discarded backing slots, Current pointer, Find dictionary identity, Lookup value, and successful reuse after rollback.
