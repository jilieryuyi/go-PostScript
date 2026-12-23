# Increment 2751 — initial dictionary forall execution-stack overflow atomicity

## Context

Increment 2750 adds exact-capacity coverage for initial dictionary forall scheduling with a width-2 key/value pair, including an existing pending execution item. The complementary failure boundary is an execution stack that can retain its pending item but cannot fit the procedure body and continuation marker.

## Scope

- Add `TestForallDictionaryExecutionStackOverflowPreservesPendingWork` to the existing `vm/vm_test.go`.
- Use a one-entry dictionary (width 2), a one-object procedure body, and an execution stack with one pending item but insufficient remaining capacity for the body plus marker.
- Assert `ErrStackOverflow`, unchanged dictionary/procedure operands, unchanged pending execution work, and no writes into unused execution backing slots.
- No production changes and no new test file.

## Status

- [x] Added exact-capacity initial dictionary forall scheduling regression for Increment 2750 to `vm/vm_test.go`.
- [x] Added initial dictionary forall execution-stack overflow atomicity regression to `vm/vm_test.go`.
- [x] Committed directly to `main`: `f8c8653e00e1bd8ba72a6c209c986abeae556d53`.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun a test the user has already executed.
- Completion: regression implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Keep related VM control-flow and stack tests together in `vm/vm_test.go`. Ignore all CI results.
