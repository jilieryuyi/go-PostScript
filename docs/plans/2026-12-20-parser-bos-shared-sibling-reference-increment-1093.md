# Increment 1093 — repeated sibling references to a shared BOS subtree

## Goal
Verify that a shared BOS array referenced by two sibling entries under the same parent is expanded independently for each occurrence, rather than being mistaken for a cycle due to leaked recursion-path marks.

## Findings
- Existing tests cover shared references across top-level roots/tokens, cyclic shared graphs, Resolver depth-first order, and AST independence.
- The materializer uses a recursion-path map and removes marks with defer after each completed subtree.
- A focused same-parent sibling-alias case is not present in the inspected coverage.
- Expected behavior: both sibling array nodes contain their own materialized child; the same encoded name triggers Resolver twice in depth-first source order; no sibling is collapsed into a cycle-closure node.

## Incremental checklist
- [x] Inspect existing shared/cyclic BOS and Resolver-order tests.
- [x] Identify missing same-parent sibling-alias coverage.
- [x] Archive this plan before test changes.
- [x] Add one grouped regression in parser/parser_test.go for two sibling references to the same shared array.
- [x] Assert both branches independently materialize the shared encoded-name child, Resolver is called twice in source order, and AST branches are distinct.
- [ ] Keep change test-only and colocated; no new test file.
- [ ] Inspect Go CI and Runner Diagnostic for the test commit.
- [ ] Run focused Parser tests and go test ./... only when an execution runner is available; no unobserved pass claims.

## Validation state
- Increment 1092 test commit: e6aa7f88cf45bb3699175dcb542ebb09c3b97e8b.
- Go CI #3197 (run 50528113251) was pending with no jobs at last inspection.
- Runner Diagnostic #2811 (run 50528113225) had validation job 155908241921 queued without logs.
- Test implementation commit: `98515c6e0952f4345911ee018e82988db73c9240`.
- Follow-up AST isolation assertion commit: `ae8196f1f506376324348313a89f556c8307d36d`.
- Go CI #3198 (run `50528289445`) was cancelled after the next push superseded it.
- Go CI #3199 (run `50528308164`) is pending; no jobs yet.
- Runner Diagnostic #2813 (run `50528308133`) is queued; no logs yet.
- No local test execution evidence is available; no pass is claimed.
