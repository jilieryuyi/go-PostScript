# Multi-level shared-cycle wrappers and repeated failure recovery — increment 108 — 2026-12-18

Branch: main
Baseline: 056dc04c00c21245862c72ef5be2f5ca9b7e0b89
Scope: Parser binary object traversal through multiple wrapper levels converging on one self-cycle, followed by depth and reference-range failures.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P108-01 | Inspect reference-range validation, depth guard and path restoration order | Completed | Identify distinct pre-recursion range failure and recursive depth failure |
| P108-02 | Add two differently deep wrapper chains converging on one self-cycle | Implemented, pending execution | First chain closes; deeper chain reaches shared cycle through another level |
| P108-03 | Fail on deeper chain at maxDepth 5 | Implemented, pending execution | Expected nesting-depth SyntaxError and exact caller map restoration |
| P108-04 | Retry at maxDepth 8 and fail on a later out-of-range reference | Implemented, pending execution | Expected range SyntaxError and exact caller map restoration |
| P108-05 | Repair final sibling and retry same graph/map | Implemented, pending execution | Both wrapper chains independently close; final integer 41 materializes |
| P108-06 | Reuse existing Parser test file/function and archive increment | Completed | No new test file or top-level test function |
| P108-07 | Execute gofmt, focused/full tests and coverage | Pending | Requires actual Go command output |

## Implementation

Extend TestBinaryObjectNodeRestoresReferencePathAfterChildFailure in parser/parser_test.go. The root references two wrapper chains of different depths that converge on a shared self-referential array, followed by an out-of-range array reference. First use maxDepth 5 to let the first chain close and reject the deeper chain at its cycle-closing node. Retry with maxDepth 8 to pass both cycle chains and reject the final out-of-range reference. Repair that final object to integer 41 and retry with the same path map. Assert exact caller map preservation after both failures and success, finite independent cycle closure in both branches, and the final integer value.

No production code changes, no new test file, and no new top-level test function.

## Verification boundary

Test changes are pending execution. Do not claim gofmt, focused/full tests, or coverage passed without actual Go command output. Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.
