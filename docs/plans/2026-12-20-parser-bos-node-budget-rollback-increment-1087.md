## Increment 1087 — BOS materialization budget rollback on failed root

- [x] Inspect existing shared-DAG, multi-root, cycle-closure, exact-boundary, and path-state regression coverage.
- [x] Identify the missing transactional invariant: a failed materialization currently leaves its caller-supplied node counter advanced even though no root Node is returned.
- [x] Archive the incremental plan before source/test changes.
- [x] Make one root materialization transactional for the node counter: preserve its entry value on any error, while retaining successful counts.
- [x] Add regression coverage for a nested failure after partial expansion, asserting both the node counter and caller path map are restored.
- [x] Verify a subsequent valid root can reuse the same counter and path state.
- [x] Keep tests grouped in parser/parser_test.go; no new test file.
- [ ] Run focused Parser tests and full go test ./... when a runner is available; record only observed results.
- [ ] Inspect Actions jobs/logs and repair concrete failures; Go CI #3192 is pending without jobs and Runner Diagnostic #2806 is queued without a runner.