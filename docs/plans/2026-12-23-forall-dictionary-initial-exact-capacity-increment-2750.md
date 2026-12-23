# Increment 2750 — initial dictionary forall scheduling at exact capacity

## Context

Increment 2749 adds failure-atomicity coverage for advancing a dictionary forall continuation when either the operand or execution stack is full. The user reported `go test ./... -count=1 -v -timeout 300s` passed, completing Increment 2749. Initial dictionary forall scheduling has a distinct width-2 capacity calculation and must be covered with pending execution work already present.

## Scope

- Add `TestForallDictionaryInitialSchedulingAtExactCapacityPreservesPendingWork` to the existing `vm/vm_test.go`.
- Use a two-entry dictionary and a procedure with one body object.
- Set operand capacity to exactly two slots for the initial key/value pair.
- Set execution capacity to exactly three slots: one pre-existing pending item, the procedure body, and the continuation marker.
- Verify initial key/value order, marker kind/index/width/ownership and snapshot contents, source-dictionary mutation isolation, and preservation of pending execution work.
- No production changes and no new test file.

## Status

- [x] Increment 2749 full-suite validation recorded from user feedback; no test rerun.
- [x] Added exact-capacity initial dictionary forall scheduling regression to `vm/vm_test.go`.
- [x] Added post-scheduling source dictionary mutation check to verify continuation snapshot isolation.
- [x] Committed directly to `main`: `1c813001637a2696e3d3aeca233c0e4a82a67cef` and `fee2873f624372630e833ef5f303dd110ee3db5d`.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun a test the user has already executed.
- Completion: regression implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Keep related VM control-flow and stack tests together in `vm/vm_test.go`. Ignore all CI results.
