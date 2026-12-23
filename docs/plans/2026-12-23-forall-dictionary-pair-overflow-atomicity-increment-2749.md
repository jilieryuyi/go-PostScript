# Increment 2749 — dictionary forall pair overflow atomicity

## Context

Increment 2748 added exact-capacity coverage for advancing a dictionary forall continuation with a two-object key/value pair. The user reported `go test ./... -count=1 -v -timeout 300s` passed, completing Increment 2748. The complementary failure boundary must prove that a pair is never partially pushed and pre-existing execution work remains unchanged when either stack lacks capacity.

## Scope

- Add `TestAdvanceForallDictionaryPairOverflowLeavesStacksUnchanged` to the existing `vm/vm_test.go`.
- Cover operand-stack overflow with one existing operand and one pending execution item.
- Cover execution-stack overflow with exactly one pending execution item and insufficient room for the procedure body plus continuation marker.
- In both cases assert `ErrStackOverflow`, unchanged operand/execution contents, and no writes into unused execution backing slots.
- No production changes and no new test file.

## Status

- [x] Increment 2748 full-suite validation recorded from user feedback; no test rerun.
- [x] Added width-2 dictionary continuation overflow atomicity regression to `vm/vm_test.go`.
- [x] Committed directly to `main`: `77c756f10089f096b37359f382d0379f1bf8973a`.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun a test the user has already executed.
- Completion: regression implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Keep related VM control-flow and stack tests together in `vm/vm_test.go`. Ignore all CI results.
