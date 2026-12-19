# Increment 694 — Three-way cross-linked BOS cycle entry and retry parity

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Expand BOS graph coverage to three distinct entry routes sharing two cross-linked array nodes. Verify branch-specific depth thresholds, cycle closure at different points, traversal-order independence, and repeated failure/success retries.

## Planned work
- [ ] Add bounded `FuzzBinaryObjectNodeThreeWayCrossLinkedCycleRetryParity` to existing `parser/parser_test.go`.
- [ ] Construct valid contiguous references: root siblings A/B/C; A→X, B→P→X, C→Q→Y; X↔Y cycle with scalar sibling under X.
- [ ] Verify exact maxDepth boundary failures from root and each branch entry.
- [ ] Retry after failures with the same caller-owned path map and verify path restoration.
- [ ] Traverse branch roots in multiple orders and enter X/Y directly; assert finite AST closure and scalar/source-position parity.
- [ ] Keep tests consolidated in the existing parser test file; avoid production changes absent a demonstrated defect.
- [ ] Update archive, plan, status, and CI observation incrementally.

## Validation
- Intended: gofmt, `go test ./parser`, `go test ./...`, focused fuzzing.
- GitHub file operations do not execute Go commands; do not claim tests passed without execution.
