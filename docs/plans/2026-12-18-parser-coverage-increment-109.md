# Cross-linked cyclic component traversal and recovery — increment 109 — 2026-12-18

Branch: main
Baseline: 4bd3a63ebf3fd540af9d5665afedb82f22dd4b8a
Scope: Parser traversal of a strongly connected binary-array component with overlapping back-edges and multiple entry points.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P109-01 | Inspect current binary array validation, depth guard and path ownership | Completed | Confirm range checks precede cycle handling and caller marks are restored |
| P109-02 | Add three-node SCC A -> B -> C -> {A, B} with root entries A, B and C | Implemented, pending execution | Each entry expands to a finite AST with back-edge leaves |
| P109-03 | Place an invalid range reference after all SCC entries | Implemented, pending execution | Range SyntaxError occurs after recursive sibling traversal |
| P109-04 | Verify caller-owned path map after failure and successful retry | Implemented, pending execution | Exact key presence and boolean values preserved |
| P109-05 | Repair trailing object and verify all SCC entry roots plus integer 43 | Implemented, pending execution | Three expanded array entries and final atom |
| P109-06 | Reuse existing Parser test file/function and archive increment | Completed | No new test file or top-level test |
| P109-07 | Execute gofmt, focused/full tests and coverage | Pending | Requires actual Go command output |

## Implementation

Extend TestBinaryObjectNodeRestoresReferencePathAfterChildFailure in parser/parser_test.go. The binary object graph contains a three-node strongly connected component: A references B, B references C, and C references both A and B. The root enters the component independently through A, B and C, then encounters an out-of-range reference. Assert the expected range SyntaxError and exact restoration of caller-owned map entries. Repair the trailing object to integer 43 and retry with the same map; verify all three entries expand as arrays, the final atom is correct, and the caller map remains unchanged.

No production code changes, no new test file, and no new top-level test function.

## Verification boundary

Test changes are pending execution. Do not claim gofmt, focused/full tests, or coverage passed without actual Go command output. Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.
