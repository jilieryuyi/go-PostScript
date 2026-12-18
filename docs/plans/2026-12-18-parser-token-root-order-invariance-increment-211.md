# Increment 211 — token-root order invariance

## Goal

Verify that reordering Token roots does not change the cloned object graph's alias topology, sequence identity relationships, or source-storage isolation.

## Findings

- `NewWithMaxDepth` prepares slice clone regions from the complete Token value list before cloning individual Token values.
- `prepareTokenSliceClones` sorts discovered backing views by address before coalescing, which should make region construction independent of Token traversal order.
- `cloneTokenValueWithSeen` registers sequence clones and marks regions populated before recursive descent. Existing tests cover many cycles, but do not directly compare graph topology across reversed Token-root orders.

## Scope

- Add one test to the existing parser/parser_test.go.
- Build one cyclic graph containing multiple BOS sequences, shared nested `[]any` views, and several Token roots into the same graph.
- Construct Parser snapshots from forward and reverse Token root order.
- Compare each snapshot's graph invariants by root identity, shared slice identity, BOS edge identity, cycle closure, and detached source storage.
- Change production code only if a reproducible order-dependent defect appears.

## Checklist

- [x] Review full-root pre-scan, address-sorted region coalescing, and clone registration order.
- [x] Archive the increment plan before implementation.
- [ ] Add forward/reverse Token-root graph topology test.
- [ ] Update development status and log.
- [ ] Run gofmt and focused/full Go tests if available; do not claim unexecuted tests passed.
- [ ] Inspect CI and record available diagnostics.

## Completion criteria

Forward and reverse Token-root order produce equivalent alias topology and cycle closure, with no caller-owned mutable storage retained in either snapshot.
