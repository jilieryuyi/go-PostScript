# Increment 1136 — Resolver mutation across transitive BOS object-table views

- **Branch:** `main`
- **Status:** regression committed; execution and CI verification pending.
- **Gap:** Existing coverage separately tests transitive BOS object-table overlap and Resolver-time mutation of pairwise-overlapping tables. It does not combine a transitive A-B-C object-table region with Resolver mutation of records visible only through later BOS roots.
- [x] Add one focused regression to existing `parser/parser_test.go`; no new test file.
- [x] Build three BOS object-table views with A overlapping B, B overlapping C, and A not directly overlapping C.
- [x] Put an encoded system name in A and visible integer records in B and C; make the shared overlap include capacity-tail records outside A's visible length.
- [x] Mutate the caller-owned B/C records during the Resolver callback.
- [x] Assert the Parser snapshot retains transitive shared offsets, detached storage, original record values, and correct AST values for all roots.
- [ ] Assert Resolver invocation count and cached Parse behavior.
- [ ] Run gofmt, focused test, and `go test ./...` when executable CI/runner is available; do not claim unexecuted checks passed.
- [ ] Inspect Go CI and Runner Diagnostic for the commit; separate runner/queue cancellation from source test failures.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- **Test organization:** append the regression beside Parser snapshot/Resolver tests in `parser/parser_test.go`.
- **Production scope:** no production code change unless regression exposes a defect.

- CI snapshot for test commit `f31a5eaee382a17438b8a4c2171c5c302f0a111e`: Go CI run `50536823338` is pending with no jobs reported yet; Runner Diagnostic run `50536823425` is queued with job `155935481771` queued and not started. No test execution result is available; neither pass nor source failure is claimed.
