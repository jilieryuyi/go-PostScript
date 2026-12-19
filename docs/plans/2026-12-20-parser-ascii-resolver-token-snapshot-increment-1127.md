# Increment 1127 — ASCII Resolver mutation isolation for the active Token snapshot

- **Branch:** `main`
- **Status:** regression committed; CI and executable test verification pending.
- **Context:** existing regressions prove Parser construction copies caller Token slices and that Resolver callbacks cannot mutate later BOS object records through caller-owned BOS storage. The direct ASCII `EncodedName` resolver path lacks the corresponding integration regression: a callback can mutate a later element of the original Token slice while the same Parse call is still in progress.
- [x] Add a focused regression adjacent to `TestParserCopiesInputTokens` in the existing `parser/parser_test.go`.
- [x] Build an input with a top-level `EncodedName`, a later ordinary atom, and EOF; mutate the caller's later Token kind/value from the Resolver callback.
- [x] Assert the caller slice reflects the mutation while the active Parser still materializes the original snapshotted atom and preserves source order/positions.
- [x] Assert resolver invocation count and cached Parse result stability.
- [ ] Keep the test in `parser/parser_test.go`; no new test file or production change unless the regression exposes a real defect.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable test access is available; do not claim unexecuted checks passed.
- [ ] Recheck current Go CI and Runner Diagnostic jobs, distinguishing queued infrastructure from source failures.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

- **Test commit:** `efc6a90cac7fbf93defb2213401eaa23c61dd43b`.
- No production changes were needed; the existing Token snapshot implementation is exercised through the previously uncovered ASCII Resolver callback path.
