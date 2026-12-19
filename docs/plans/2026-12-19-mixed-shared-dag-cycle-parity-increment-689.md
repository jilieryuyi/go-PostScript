# Increment 689 — Mixed shared DAG and cycle traversal parity

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Cover a BOS object graph that combines a shared acyclic subgraph, a cycle-closing edge, and independent siblings. Verify traversal-order independence, finite cycle materialization, sibling isolation, and caller path-map restoration.

## Planned work
- [ ] Add bounded `FuzzBinaryObjectNodeMixedSharedDAGCycleParity` to existing `parser/parser_test.go`.
- [ ] Build two sibling arrays that converge on the same nested array object; that nested array has a back-edge to close a cycle.
- [ ] Verify both sibling expansions remain finite and preserve their distinct scalar siblings.
- [ ] Vary scalar payloads, source positions, and traversal order; verify independent roots can be parsed before/after the parent.
- [ ] Verify caller path marks remain unchanged after each traversal.
- [ ] Keep all tests in `parser/parser_test.go`; do not add test files or change production code unless a reproducible defect is exposed.
- [ ] Update plan, status, and incremental archive with completed state.
- [ ] Record Go/CI validation honestly; CI failure must not block independent progress.

## Validation
- Intended: `gofmt -w parser/parser_test.go`, `go test ./parser`, `go test ./...`, and focused fuzzing.
- Current limitation: GitHub file operations do not execute Go commands. No test result will be claimed unless actually observed.
