# Increment 1120 — cyclic overlapping []any views across token roots

- **Branch:** `main`
- **Status:** planned; regression implementation and CI verification pending.
- **Gap:** existing tests separately cover self-referential `[]any` graphs and overlapping slice-view preservation. They do not directly cover a cyclic graph whose edges cross partially overlapping views with different offsets/capacities, where each view is independently used as a token payload.
- [ ] Add `TestNewPreservesOverlappingCyclicAnySliceViewsAcrossTokens` to existing `parser/parser_test.go`; do not create a new test file.
- [ ] Construct mutually recursive overlapping views over one caller-owned backing array.
- [ ] Verify Parser snapshots retain exact view lengths/capacities and both cycle edges close onto cloned views, not caller slices.
- [ ] Mutate caller backing after `New`; verify cloned graph stability.
- [ ] Mutate through one cloned view and verify the overlapping view sees the same cloned slot.
- [ ] Run gofmt, focused parser tests, and full Go tests if an execution environment is available; record only observed results.
- [ ] Recheck CI jobs/logs for Increment 1119 and this increment; distinguish queue/runner infrastructure failures from source/test failures.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- **Test organization:** retain all parser regression cases in `parser/parser_test.go`.
