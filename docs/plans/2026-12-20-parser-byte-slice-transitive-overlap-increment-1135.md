# Increment 1135 — Transitive overlap merging for byte-slice snapshots

- **Branch:** `main`
- **Status:** plan archived; implementation pending.
- **Gap:** Existing byte-slice snapshot tests cover pairwise overlap and cross-root sharing, but do not directly exercise a transitive overlap chain where view A overlaps B, B overlaps C, and A does not directly overlap C.
- [ ] Add a focused regression to the existing `parser/parser_test.go`; do not add a new test file.
- [ ] Construct three caller-owned `[]byte` views with distinct starting offsets and capacities forming a transitive overlap chain.
- [ ] Expose the views through independent token roots and a nested BOS payload to exercise graph discovery order.
- [ ] Assert one detached backing region is retained across all views, including full-capacity bytes beyond visible lengths.
- [ ] Assert caller mutation cannot affect snapshots and snapshot mutation is visible through every overlapping view but never escapes to caller storage.
- [ ] Run gofmt, focused Parser test, and `go test ./...` when execution is available; do not claim unexecuted checks passed.
- [ ] Inspect CI and Runner Diagnostic for the resulting commit; classify runner queue/cancellation separately from source failures.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` incrementally.
- **Test organization:** keep all Parser snapshot regressions in `parser/parser_test.go`.
- **Production scope:** no production change unless regression demonstrates a defect.
