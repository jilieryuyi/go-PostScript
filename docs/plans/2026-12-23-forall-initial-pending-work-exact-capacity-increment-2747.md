# Increment 2747 — forall initialization at exact capacity with pending work

## Context

Increment 2746 added an initialization-overflow regression with one pre-existing execution item. The user subsequently reported that the full Go test command passed, so Increment 2746 is complete. Increment 2745 already covers exact capacity for the continuation path, but not initial `operatorForall` scheduling when the execution stack is non-empty.

## Scope

- Add `TestForallInitialSchedulingAtExactCapacityPreservesPendingWork` to the existing `vm/vm_test.go`.
- Start with one pending execution item and leave exactly enough capacity for the forall procedure body plus continuation marker.
- Verify initial scheduling succeeds, the first iteration value is pushed, procedure work is above the continuation marker, and the original pending item remains below both.
- Verify the continuation retains the expected snapshot/index/width/ownership state.
- No production changes and no new test file.

## Status

- [x] Increment 2746 full-suite validation recorded from user feedback; no test rerun.
- [x] Exact-capacity pending-work regression added to `vm/vm_test.go`.
- [x] Change committed directly to `main`: `eceedb44a728a6faa8e7d7519cd7717cabf48378`.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun a test the user has already executed.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Keep related VM control-flow and stack tests together in `vm/vm_test.go`. Ignore all CI results.
