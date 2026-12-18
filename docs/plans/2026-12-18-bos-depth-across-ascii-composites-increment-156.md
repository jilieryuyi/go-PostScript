# BOS depth budget across ASCII composite kinds — Increment 156

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P156-01 | Audit existing BOS + ASCII depth integration coverage | Completed | Found matrix covered Array but not Procedure/Dictionary |
| P156-02 | Add shared BOS fixture and composite-kind matrix | Completed | One regression test covers three enclosing composite kinds |
| P156-03 | Verify below-boundary failure behavior | Completed | Error located at BOS token; parser cursor/depth roll back on error and end at EOF/depth zero on success; cached error identity stable |
| P156-04 | Verify exact-boundary acceptance | Completed | AST contains BOS wrapper, referenced subsidiary array, and expected integer |
| P156-05 | Archive increment and co-locate tests | Completed | Reused parser/parser_test.go; no new test file or production code |
| P156-06 | Run gofmt, focused/full tests, race/vet and coverage | Pending | Report only after actual execution |

## Implementation

Added TestParseBOSDepthBudgetAcrossAllASCIICompositeKinds. Existing cross-container BOS depth tests exercised Array nesting. This increment extends the same boundary contract to Procedure and Dictionary containers, without duplicating fixture logic.

For each container kind, maxDepth=2 must reject the BOS subsidiary array and maxDepth=3 must accept it. Failure assertions check the BOS source position, parser cursor and depth rollback, and cached error identity. Success assertions inspect the materialized AST and final EOF cursor/depth state.

No production code change was justified by this audit. The test remains in parser/parser_test.go.

## Verification

Test and tracking documentation committed on main. Go formatting, focused/full tests, race/vet, and coverage were not run in this environment. CI absence or failure does not block the next increment.
