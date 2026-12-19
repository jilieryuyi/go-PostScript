# Increment 696 — Four-node cycle entry and traversal-order parity

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Extend cycle-depth coverage from three to four linked nodes. Exercise four wrapper paths entering the same X→Y→Z→W→X cycle at different nodes, with a scalar sibling on X. Validate exact depth boundaries, finite closure shape, retry isolation, and root child traversal order.

## Planned work
- [ ] Archive this plan before implementation.
- [ ] Add bounded `FuzzBinaryObjectNodeFourNodeCycleEntryOrderParity` to existing `parser/parser_test.go`.
- [ ] Build a valid contiguous BOS graph with root branches A/B/C/D entering X/Y/Z/W respectively.
- [ ] Verify maxDepth fail/pass boundaries from root, each wrapper, and each cycle node.
- [ ] Check cycle AST shape and scalar payload/source positions from each entry point.
- [ ] Reuse one caller path map across alternating failures, successes, and traversal orders.
- [ ] Update the plan archive, `DEVELOPMENT_PLAN.md`, and `DEVELOPMENT_STATUS.md`.
- [ ] Record CI independently; CI unavailability must not block development.

## Validation
- Intended: gofmt, `go test ./parser`, `go test ./...`, focused fuzzing.
- GitHub file operations do not execute Go commands; report unexecuted validation honestly.
