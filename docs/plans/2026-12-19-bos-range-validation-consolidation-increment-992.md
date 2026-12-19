# Increment 992 — Consolidate BOS array-reference range validation

- [x] Refresh `main` and inspect the current Type 9 BOS materialization path.
- [x] Confirm negative `Offset` and `Length` are rejected immediately after decoding the Type 9 payload, before metadata comparison and before cycle/depth handling.
- [x] Remove the now-unreachable duplicate negative-range guard later in the same branch.
- [x] Retain subtraction-based upper-bound validation (`Length > len(Objects)-Offset`) to avoid integer overflow.
- [ ] Verify the production change in CI; Go CI #3047 and #3048 were still queued/pending at the last check.
- [ ] Re-run Parser coverage from CI and confirm whether the structural-payload regression closes the 660/661 statement gap.
- [ ] Continue fixing remaining Parser BOS/resolver regressions and independent Lexer/Object/VM failures using fresh diagnostics.

## Implementation

- `parser/parser.go`: Type 9 negative range validation remains at the earliest validation point; removed duplicate negative check after token construction. Upper bound check remains overflow-safe.
- Commit: `d2b8f125ef71025ec91dbc8a68c159b49b75b44d`.
- No test file added; existing `TestBinaryObjectNodeRejectsNegativeRangesBeforeCycleAndDepthShortcuts` covers negative offsets and lengths.
- No local Go test execution is claimed.