# Increment 693 — Shared subtree depth parity and branch-order coverage

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Extend BOS graph traversal coverage from a single shared leaf-array to a multi-level shared subtree. Exercise shallow-first and deep-second sibling traversal, exact maxDepth boundaries, alternate roots, and repeated retries.

## Planned work
- [ ] Add bounded `FuzzBinaryObjectNodeSharedSubtreeDepthOrderParity` to existing `parser/parser_test.go`.
- [ ] Build a valid contiguous object layout with root siblings taking different-depth paths to one shared X→Y subtree.
- [ ] Assert shallow-first then deep-second traversal at the exact successful boundary.
- [ ] Assert one-less maxDepth fails at the deep route and restores caller path state.
- [ ] Retry using the same path map, then traverse each branch and shared X/Y roots in alternate order.
- [ ] Verify finite AST shape, both shared subtree levels, scalar payload, and source positions.
- [ ] Keep tests grouped in the existing parser test file; avoid production changes absent a demonstrated defect.
- [ ] Update plan/status incrementally and record CI independently.

## Validation
- Intended: gofmt, `go test ./parser`, `go test ./...`, focused fuzzing.
- GitHub file operations do not execute Go commands; report unexecuted validation honestly.
