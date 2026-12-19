# Increment 690 — Multi-node cross-linked BOS cycle traversal

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Exercise a strongly connected two-node BOS subgraph referenced by multiple sibling arrays. Verify each entry path closes only its active recursion cycle, preserves scalar siblings, and leaves caller-owned path marks intact.

## Planned work
- [ ] Add bounded `FuzzBinaryObjectNodeMultiNodeCycleEntryParity` to existing `parser/parser_test.go`.
- [ ] Construct root siblings A/B that reference shared X/Y nodes in opposite order; X and Y reference each other.
- [ ] Check finite AST shape from A and B entry paths, including the correct cycle-closing node at each entry.
- [ ] Vary scalar payloads and source positions; verify each branch's distinct leaves.
- [ ] Exercise independent X/Y root traversals in both orders and preserve caller path marks.
- [ ] Keep tests in `parser/parser_test.go`; no extra test file or production change unless a reproducible defect is exposed.
- [ ] Update the development plan, status, and this archive incrementally.
- [ ] Record Go/CI validation honestly; CI failure does not block progress.

## Validation
- Intended: `gofmt -w parser/parser_test.go`, `go test ./parser`, `go test ./...`, focused fuzzing.
- Limitation: GitHub file operations do not execute Go commands; no pass is claimed without observed execution.
