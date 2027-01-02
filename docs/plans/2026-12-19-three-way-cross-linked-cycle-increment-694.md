# Increment 694 — Three-way cross-linked BOS cycle entry and retry parity

Date: 2026-12-19
Branch: main
Status: Implemented; Go validation pending

## Objective
Expand BOS graph coverage to three distinct entry routes sharing two cross-linked array nodes. Verify branch-specific depth thresholds, cycle closure at different points, traversal-order independence, and repeated failure/success retries.

## Completed work
- [x] Added bounded `FuzzBinaryObjectNodeThreeWayCrossLinkedCycleRetryParity` to existing `parser/parser_test.go`.
- [x] Built valid contiguous references: root siblings A/B/C; A→X, B→P→X, C→Q→Y; X↔Y cycle with scalar sibling under X.
- [x] Verified depth boundaries: root 5/6, A 3/4, B 4/5, C 4/5, X 2/3, Y 2/3 (failure/success).
- [x] Verified depth errors include supplied source line/column and caller path map is restored after every failure.
- [x] Reused the same caller-owned path map for each successful retry and for subsequent alternate-entry traversals.
- [x] Asserted finite X/Y cycle closures, branch-specific AST shape, scalar payload/source positions, and alternate traversal order.
- [x] Kept tests consolidated in `parser/parser_test.go`; no production changes and no additional test file.

## Validation
- [ ] `gofmt -w parser/parser_test.go` — not executed; GitHub file operations do not run Go tools.
- [ ] `go test ./parser` — not executed.
- [ ] `go test ./...` — not executed.
- [ ] Focused fuzzing — not executed.
- [x] Push-workflow lookup for final test commit `6d8f10882321548e6718f5d68910a478f481d4eb` returned no workflow runs; no CI pass is claimed.
- CI failure/unavailability does not block independent development.

## Commits
- Plan archive: `099e14c77f89924f25a2ab292ec7f4b10897c506`
- Plan index: `43feb01ce39e8dd961f87c9553d788ea579815e7`
- Test implementation: `bc56544804b38f2d1d0cc0bc1e36d635228882ea`
- Root depth-boundary correction: `6d8f10882321548e6718f5d68910a478f481d4eb`
