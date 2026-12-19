# Increment 695 — Three-node cross-cycle depth and retry isolation

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Exercise a three-node directed cycle X→Y→Z→X with branch-specific entry wrappers and a scalar sibling. Validate cycle closure depths from all three cycle nodes, branch entries, and root; repeatedly alternate failed and successful traversals using the same caller path map.

## Planned work
- [ ] Add bounded `FuzzBinaryObjectNodeThreeNodeCrossCycleRetryIsolation` to existing `parser/parser_test.go`.
- [ ] Construct valid contiguous references for root→A/B/C, A→X, B→P→Y, C→Q→Z, and X→Y→Z→X.
- [ ] Verify exact maxDepth failure/success boundaries from root, A/B/C, and X/Y/Z.
- [ ] Alternate failures and successes on one caller-owned path map; assert every caller mark is restored.
- [ ] Verify finite cycle closure at the correct node for each entry root and scalar/source-position parity.
- [ ] Keep tests consolidated; no extra test file or production change unless a defect is demonstrated.
- [ ] Update archive, plan, status, and CI observation.

## Validation
- Intended: gofmt, `go test ./parser`, `go test ./...`, focused fuzzing.
- GitHub file operations do not execute Go commands; report unexecuted validation honestly.
