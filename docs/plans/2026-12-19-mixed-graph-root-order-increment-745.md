# Increment 745 — mixed graph snapshot invariance under Token root order

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Regression test and documentation committed; runtime validation pending.

## Audit finding
Existing TestNewTokenRootOrderDoesNotChangeCloneGraph covers a multi-sequence []any/BOS cycle but not the combined cross-type shared []byte payload introduced in Increment 744. The combined graph needed explicit forward/reverse root-order coverage.

## Implementation
Added TestNewMixedAnyBOSCycleIsIndependentOfTokenRootOrder to parser/parser_test.go.

The test builds one source graph in which []any points to a BOS sequence, the BOS object table points back to the same []any, and the same []byte backing is reachable from both the container and BOS object table. It constructs two parser snapshots using forward and reverse token-root order.

Assertions cover cycle identity, shared byte alias topology, source detachment, per-snapshot mutation propagation, and isolation between the two snapshots and caller-owned storage.

No production source changes and no new test file.

## Completion checklist
- [x] Audit existing order-invariance coverage.
- [x] Add forward/reverse root-order regression for mixed cyclic graph.
- [x] Assert cycle and byte alias topology for both snapshots.
- [x] Assert independent snapshot mutation and caller-storage isolation.
- [x] Keep tests consolidated in parser/parser_test.go.
- [x] Update DEVELOPMENT_PLAN.md and DEVELOPMENT_STATUS.md.
- [ ] Run gofmt, focused regression, go test ./parser, go test ./..., race, vet, and coverage.
- [ ] Review CI independently; CI failure does not block the next increment.

## Validation
GitHub file operations do not execute Go commands. Formatting, compilation, and tests have not been run in this session; no passing result is claimed.

## CI follow-up
- Go CI #2567 and Runner Diagnostic #2181 failed on test commit 42cd02d.
- Both jobs exposed null step lists and log URLs; downloading either log returned BlobNotFound (404).
- The failure cause is unknown. No local formatting, compilation, or test pass is claimed.
