# Increment 1135 — Transitive overlap merging for byte-slice snapshots

- **Branch:** `main`
- **Status:** regression committed; execution and CI verification pending.
- **Gap:** Existing byte-slice snapshot tests cover pairwise overlap and cross-root sharing, but do not directly exercise a transitive overlap chain where view A overlaps B, B overlaps C, and A does not directly overlap C.
- [x] Add a focused regression to the existing `parser/parser_test.go`; do not add a new test file.
- [x] Construct three caller-owned `[]byte` views with distinct starting offsets and capacities forming a transitive overlap chain.
- [x] Expose the views through independent token roots and a nested BOS payload to exercise graph discovery order.
- [x] Assert one detached backing region is retained across all views, including full-capacity bytes beyond visible lengths.
- [x] Assert caller mutation cannot affect snapshots and snapshot mutation is visible through every overlapping view but never escapes to caller storage.
- [ ] Run gofmt, focused Parser test, and `go test ./...` when execution is available; do not claim unexecuted checks passed.
- [ ] Inspect CI and Runner Diagnostic for the resulting commit; classify runner queue/cancellation separately from source failures.
- [x] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` incrementally.
- **Test organization:** keep all Parser snapshot regressions in `parser/parser_test.go`.
- **Production scope:** no production change unless regression demonstrates a defect.

- CI snapshot for regression commit `46b8cc90993fa02ac02cd54f11c86600a4228a98`: Go CI run `50536608140` is pending and reports no jobs yet; Runner Diagnostic run `50536608102` is queued, with job `155934821105` queued and not started. Previous Go CI run `50536578067` for initial test commit `bf17b3f5e298a4e7e56bb3aa1dd0e4fa59d99f99` was cancelled. No successful or failing test result is available yet.
