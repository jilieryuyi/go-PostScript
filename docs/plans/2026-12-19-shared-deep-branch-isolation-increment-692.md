# Increment 692 — Shared deep-node branches and failure isolation

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Exercise two sibling branches that converge on one shared deep BOS node. Force one branch to exceed maxDepth while the other remains shallow, then retry from alternate roots and verify no traversal-path leakage.

## Planned work
- [ ] Add bounded `FuzzBinaryObjectNodeSharedDeepBranchFailureIsolation` to `parser/parser_test.go`.
- [ ] Construct a valid contiguous BOS layout with root branches A/B, shared deep node X, and distinct branch leaves.
- [ ] Verify the depth limit fails only when traversal reaches the deep shared node and does not corrupt the sibling branch.
- [ ] Retry with sufficient depth using the same caller-owned path map.
- [ ] Traverse A, B, and X as independent roots in multiple orders; compare shared-node AST shape and leaf payloads.
- [ ] Preserve sentinel path marks and test both success and failure cleanup.
- [ ] Correct the previous increment's BOS fixture if inspection shows invalid object indices/ranges; record that repair explicitly.
- [ ] Keep all tests in `parser/parser_test.go`; no extra test file or production changes unless a reproducible defect is exposed.
- [ ] Update plan/status incrementally and record CI independently.

## Validation
- Intended: `gofmt -w parser/parser_test.go`, `go test ./parser`, `go test ./...`, focused fuzzing.
- Limitation: GitHub file operations do not execute Go commands; no pass is claimed without observed execution.
