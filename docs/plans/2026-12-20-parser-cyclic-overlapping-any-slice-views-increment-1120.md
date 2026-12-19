# Increment 1120 — cyclic overlapping []any views across token roots

- **Branch:** `main`
- **Status:** regression committed; CI and executable test verification pending.
- **Gap:** existing tests separately cover self-referential `[]any` graphs and overlapping slice-view preservation. They did not directly cover a cyclic graph whose edges cross partially overlapping views with different offsets/capacities, where each view is independently used as a token payload.
- [x] Add `TestNewPreservesOverlappingCyclicAnySliceViewsAcrossTokens` to existing `parser/parser_test.go`; no new test file.
- [x] Construct mutually recursive overlapping views over one caller-owned backing array.
- [x] Verify exact view lengths/capacities and that both cycle edges close onto the corresponding cloned token views.
- [x] Verify the token views preserve shared overlap while detaching from caller-owned backing.
- [x] Mutate caller backing after `New`; verify cloned graph stability.
- [x] Mutate through one cloned view and verify the overlapping view sees the same cloned slot.
- [ ] Run gofmt, focused parser tests, and full Go tests; execution evidence is not yet available, so no pass is claimed.
- [ ] Recheck CI jobs/logs for Increment 1119 and this increment; distinguish queue/runner infrastructure failures from source/test failures.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- **Test commit:** `3fdcd3fb8d15a880ac7ebaef7e17271bcbe452b3`.
- **Test organization:** retained in `parser/parser_test.go`; no additional test file.
