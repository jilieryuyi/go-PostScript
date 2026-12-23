# Increment 2755 — dictionary forall snapshot across membership mutation

## Context

Existing dictionary forall coverage verifies that overwriting an existing value during iteration does not change the captured key/value snapshot. It does not explicitly lock down membership changes: deleting a not-yet-visited key and inserting a new key must not remove the deleted entry from the active iteration or add the new entry to it.

## Scope

- Add `TestForallUsesDictionarySnapshotWhenProcedureChangesMembership` to the existing `vm/vm_test.go`.
- During each procedure invocation, delete key `b` and insert key `c`.
- Assert iteration still yields the original snapshot pairs `a/1` and `b/2`, while the live dictionary reflects deletion of `b` and insertion of `c/3`.
- No production changes and no new test file.

## Status

- [x] Increment 2754 full-suite validation recorded from user feedback; no test rerun.
- [x] Added dictionary membership-mutation snapshot regression to `vm/vm_test.go`.
- [x] Committed directly to `main`: `d897c640acdf1cc4cbe4e52cebb04a9ec9f8c2f9`.
- [x] Full-suite validation confirmed by user feedback: `go test ./... -count=1 -v -timeout 300s` passed; no test rerun.
- [x] Increment 2755 completed and validated (100%).

## Constraints

Keep related VM control-flow and stack tests together in `vm/vm_test.go`. Ignore all CI results.
