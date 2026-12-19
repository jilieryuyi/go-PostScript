# Increment 1094 — depth-counter overflow through a mutual-cycle closure

## Goal
Lock down the depth-overflow ordering for a mutual BOS cycle when the traversal reaches math.MaxInt and the next edge closes a cycle. The depth-overflow marker must be rejected before the path map can short-circuit the cycle closure.

## Findings
- Existing tests cover ordinary depth overflow, max-int nested arrays, cycle closure at exact finite limits, and shared-subgraph path-dependent depth.
- The missing focused case is a mutual cycle A -> B -> A entered at maxDepth=math.MaxInt and initial depth math.MaxInt-1. The final A reference carries the overflow marker and must fail even though A is already on the current path.
- The root materialization transaction should restore the node counter, and deferred path cleanup should remove both traversal marks.

## Incremental checklist
- [x] Inspect existing BOS depth, cycle, shared-DAG, and budget tests.
- [x] Identify the mutual-cycle overflow closure edge as a distinct boundary.
- [x] Archive this plan before test changes.
- [x] Add a grouped regression to parser/parser_test.go for A -> B -> A at math.MaxInt boundary.
- [x] Assert depth error, original source position, budget rollback, and complete path cleanup.
- [ ] Keep test colocated; no production change or new test file unless a demonstrated defect requires it.
- [ ] Inspect Go CI and Runner Diagnostic for the latest main commits.
- [ ] Run focused and full tests only when execution logs become available; do not infer success.

## Validation state
- Latest test commit before this increment: ae8196f1f506376324348313a89f556c8307d36d.
- Test commit: `8c83f99d509627245195b86c9d1b3dbd11f00e2a`.
- Go CI #3199 (run 50528308164) pending with no jobs at last inspection.
- Runner Diagnostic #2813 (run 50528308133) queued with one queued validation job and no logs.
- CI discovery immediately after the test push returned no workflow runs yet; Runner Diagnostic #2813 remains queued without logs.
- No test execution evidence available.
