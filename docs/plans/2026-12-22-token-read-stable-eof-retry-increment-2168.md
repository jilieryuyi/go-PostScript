# Increment 2168 — Token-followed read/readline stable EOF retries

## Context
Increment 2167 establishes that the first read observing EOF propagates the underlying Close error, while subsequent read retries against the terminally closed file return stable EOF (`false`). The corresponding readline retry returns an empty string and `false`.

Two combined-path regressions still encoded the older Increment 2163 expectation that retries return a `file is closed` error.

## Scope
- Update the existing token → read regression to assert a successful `false` result after the first Close error.
- Update the existing token → readline regression to assert an empty substring and `false` after the first Close error.
- Retain first-attempt error propagation, operand atomicity, and exactly-once host Close assertions.
- Keep tests in `vm/vm_test.go`; do not add a test file.
- Leave token-on-closed-file behavior and caller-owned `readstring`/`readhexstring` EOF ownership unchanged.

## Progress
- [x] Reconcile the stale expectations with Increment 2167 and the direct read/readline lifecycle regressions.
- [x] Update both combined-path tests.
- [x] Update `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_LOG.md`.
- [ ] Run focused and full Go tests locally (not executed in this increment).

**Status:** test changes committed; runtime verification pending. CI results are intentionally ignored.
