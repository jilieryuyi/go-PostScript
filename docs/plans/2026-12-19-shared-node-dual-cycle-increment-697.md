# Increment 697 — Shared-node dual-cycle traversal and retry parity

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Cover two distinct directed cycles that share node X: X→Y→X and X→Z→W→X. Verify that traversal expands both outgoing branches, closes each cycle at the correct active-path node, and restores caller-owned path state after depth failures and retries.

## Planned work
- [ ] Archive this plan before implementation.
- [ ] Add bounded `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity` to `parser/parser_test.go`.
- [ ] Construct contiguous BOS references for root→A/B/C, A→X, B→Y, C→Z, X→[Y,Z,scalar], Y→X, Z→W, W→X.
- [ ] Verify exact fail/pass depth boundaries from root, A/B/C, and X/Y/Z/W.
- [ ] Assert both cycle closures independently, including the second branch after the first cycle has closed.
- [ ] Reuse one caller-owned path map across failures, retries, and alternate entry order; verify caller marks remain unchanged.
- [ ] Update archive, development plan, and development status.
- [ ] Record CI outcome independently; do not block subsequent work on CI failure.

## Validation
- Intended: gofmt, `go test ./parser`, `go test ./...`, focused fuzzing.
- GitHub file operations do not execute Go commands; report unexecuted validation honestly.
