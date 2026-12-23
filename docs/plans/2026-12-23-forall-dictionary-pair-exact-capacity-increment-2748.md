# Increment 2748 — dictionary forall pair at exact operand and execution capacity

## Context

Increment 2747 adds exact-capacity coverage for initial forall scheduling with one pending execution item and a single-value iteration. The user reported the full Go test suite passed, completing Increment 2747. Dictionary forall differs because each iteration contributes a key/value pair (width 2), so its exact operand-capacity boundary deserves direct continuation coverage.

## Scope

- Add `TestAdvanceForallDictionaryPairSchedulesAtExactStackCapacity` to the existing `vm/vm_test.go`, adjacent to the existing forall continuation capacity tests.
- Use a width-2 marker with a two-entry key/value snapshot, advancing to the second pair.
- Set operand capacity to exactly two slots and execution capacity to exactly the procedure body plus continuation marker, while retaining one pre-existing execution item.
- Verify the second key/value pair is pushed in order, the continuation snapshot is detached and advances to index 2, and pending execution work remains intact.
- No production changes and no new test file.

## Status

- [x] Increment 2747 full-suite validation recorded from user feedback; no test rerun.
- [x] Added exact-capacity width-2 dictionary continuation regression to `vm/vm_test.go`.
- [x] Committed directly to `main`: `9f4ab350a50ed8206170e3d125470d3472fbfe75`.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun a test the user has already executed.
- Completion: regression implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Keep related VM control-flow and stack tests together in `vm/vm_test.go`. Ignore all CI results.
