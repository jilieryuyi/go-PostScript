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
- [x] Add forward/reverse Token-root graph topology test.
- [ ] Update development status and log.
- [ ] Run gofmt and focused/full Go tests if available; do not claim unexecuted tests passed.
- [x] Inspect CI and record available diagnostics.

## Implementation notes

- Added `TestNewTokenRootOrderDoesNotChangeCloneGraph` to the existing parser/parser_test.go.
- The fixture contains three BOS sequences, a shared `[]any` payload, a nested payload, and cross-region cycle edges. Two Parser snapshots are built from forward and reverse Token-root orders.
- Both snapshots assert identical graph invariants: root-to-sequence mapping, shared slice identity, BOS-to-payload aliases, cycle closure, and detached sequence/slice storage.
- No production change was made because the complete-root pre-scan and address-sorted region coalescing already make the reviewed algorithm order-independent by design.

## CI diagnostics

- Go CI Run `50320952010` (#1770), Job `155223386681`, and Runner Diagnostic Run `50320951991` (#1384), Job `155223385671`, completed with failure.
- The Jobs API returned `steps: null` and `logs_url: null` for both jobs; no step-level failure or test output was available.
- Local `gofmt` and Go tests were not executed; test status remains unverified.

## Completion criteria

Forward and reverse Token-root order produce equivalent alias topology and cycle closure, with no caller-owned mutable storage retained in either snapshot.
