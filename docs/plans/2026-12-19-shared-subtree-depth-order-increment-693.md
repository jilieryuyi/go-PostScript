# Increment 693 — Shared subtree depth parity and branch-order coverage

Date: 2026-12-19
Branch: main
Status: Implemented; Go validation pending

## Objective
Extend BOS graph traversal coverage from a single shared leaf-array to a multi-level shared subtree. Exercise shallow-first and deep-second sibling traversal, exact maxDepth boundaries, alternate roots, and repeated retries.

## Completed work
- [x] Added bounded `FuzzBinaryObjectNodeSharedSubtreeDepthOrderParity` to existing `parser/parser_test.go`.
- [x] Built valid contiguous BOS references: root→A→X→Y and root→B→P→X→Y; A and B converge on shared X→Y.
- [x] Verified shallow-first traversal fits maxDepth 4 while the deeper sibling path fails at Y at the same limit.
- [x] Verified depth error includes the supplied source line/column and caller path marks are restored.
- [x] Reused the same path map to traverse B independently at maxDepth 4, then successfully retried the full root at maxDepth 5.
- [x] Asserted both expanded X→Y subtrees, scalar payload/source positions, and direct X/Y entry parity.
- [x] Kept tests grouped in `parser/parser_test.go`; no production changes and no additional test file.

## Validation
- [ ] `gofmt -w parser/parser_test.go` — not executed; GitHub file operations do not run Go tools.
- [ ] `go test ./parser` — not executed.
- [ ] `go test ./...` — not executed.
- [ ] Focused fuzzing — not executed.
- [x] Push-workflow lookup for test commit `03d8e556d81d32f5bc3483da87e706a616452313` returned no workflow runs; no CI pass is claimed.
- CI failure/unavailability does not block independent development.

## Commits
- Plan archive: `c7c6a8eb5c16c9434f44688682534a80ab1ef46b`
- Plan index: `9e297c1d5b47db20d6989c3a11137e763f90690f`
- Test: `03d8e556d81d32f5bc3483da87e706a616452313`
