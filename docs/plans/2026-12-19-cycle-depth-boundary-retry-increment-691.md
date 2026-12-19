# Increment 691 — BOS cycle max-depth boundary and retry parity

Date: 2026-12-19
Branch: main
Status: Implemented; Go validation pending

## Objective
Verify that maxDepth is enforced before cycle termination, including a cycle-closing array reference, and that failures restore caller-owned recursion-path marks so a higher-depth retry and alternate entry roots remain valid.

## Completed work
- [x] Added bounded `FuzzBinaryObjectNodeCycleDepthBoundaryRetryParity` to existing `parser/parser_test.go`.
- [x] Constructed root → A → B → A with B's scalar sibling represented by a contiguous BOS reference span.
- [x] Verified exact thresholds from root (3 fails / 4 succeeds), A (2 / 3), and B (2 / 3); cycle-closing arrays consume depth.
- [x] Verified depth errors include the supplied source line/column.
- [x] Reused each caller path map for failure then successful retry; checked overlapping false marks and unrelated true/false sentinels remain unchanged.
- [x] Asserted entry-specific finite AST cycle closure and scalar payload/source positions.
- [x] Varied traversal order; kept all tests in `parser/parser_test.go`, with no extra test file or production change.

## Validation
- [ ] `gofmt -w parser/parser_test.go` — not executed; GitHub file operations do not run Go tools.
- [ ] `go test ./parser` — not executed.
- [ ] `go test ./...` — not executed.
- [ ] Focused fuzzing — not executed.
- [x] Go CI run `50447709188` and Runner Diagnostic run `50447709198` both failed for test correction commit `5f9028590d1a49267c2f0579e16fbd0fb569935c`. Job records expose no step details/logs, so the failure cause is unconfirmed; no CI pass is claimed.
- CI failure/unavailability does not block independent development.

## Commits
- Plan archive: `51078878ff6032e4e7478c0d39a2e263adc1a21d`
- Plan index: `0dc2340c62a2b62dbceb6219282a76608bf0f588`
- Initial test: `37b0017eda40276b380b090fd14e4abcf7bc5e63`
- Fixture and position correction: `5f9028590d1a49267c2f0579e16fbd0fb569935c`
