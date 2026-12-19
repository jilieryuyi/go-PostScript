# Increment 1121 — overlapping []byte token payload snapshot isolation

- **Branch:** `main`
- **Status:** planned; regression implementation and CI verification pending.
- **Gap:** parser snapshot cloning has a dedicated byte-slice region merger and offset remapping path, but current parser regression coverage does not directly exercise partially overlapping `[]byte` views supplied by separate tokens. This leaves byte offset/capacity mapping and detached shared-storage semantics without a focused regression.
- [ ] Add `TestNewPreservesOverlappingByteSliceViewsAcrossTokens` to existing `parser/parser_test.go`; do not create a new test file.
- [ ] Supply two views into one byte backing array with different starting offsets, lengths, and capacities.
- [ ] Verify cloned views preserve exact len/cap and overlapping byte address identity.
- [ ] Verify cloned storage is detached from caller backing and retains values after caller mutation.
- [ ] Mutate an overlapping byte through one snapshot and verify the other view sees it while caller storage remains unchanged.
- [ ] Run gofmt, focused parser tests, and full Go tests if execution is available; record only observed results.
- [ ] Recheck Go CI / Runner Diagnostic runs and distinguish queued/cancelled runner conditions from source failures.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- **Test organization:** retain parser regression in `parser/parser_test.go`.
