# Connected strongly connected components and staged retry — increment 110 — 2026-12-18

Branch: main
Baseline: e54bf45064fe440b134b7dee490f6c50167eb1b7
Scope: Parser traversal across two connected cyclic components, with a nested depth failure, later range failure and final retry.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P110-01 | Inspect binary array validation and path restoration | Completed | Preserve existing validation and ownership semantics |
| P110-02 | Add two connected SCCs with nested and direct entry to the second SCC | Implemented, pending execution | First component reaches second; root also enters second independently |
| P110-03 | Trigger depth failure inside the nested second component | Implemented, pending execution | Expected nesting-depth SyntaxError and exact caller map preservation |
| P110-04 | Retry at greater depth and trigger trailing range failure | Implemented, pending execution | Expected out-of-range SyntaxError and exact caller map preservation |
| P110-05 | Repair trailing object and retry same graph/map | Implemented, pending execution | Both SCCs expand finitely; direct and nested second-component entries work; final integer 47 |
| P110-06 | Reuse existing Parser test file/function and archive increment | Completed | No new test file or top-level test |
| P110-07 | Execute gofmt, focused/full tests and coverage | Pending | Requires actual Go command output |

## Implementation

Extend TestBinaryObjectNodeRestoresReferencePathAfterChildFailure in parser/parser_test.go. The graph contains SCC1 A <-> B, an edge from A's sibling C to SCC2, and SCC2 D <-> E with F pointing to E. The root also references D directly and ends with an out-of-range array reference. First run with maxDepth 5 to fail within the nested second component; then retry at maxDepth 8 to reach the trailing range error. Repair the trailing object to integer 47 and retry using the same path map. Check exact caller map restoration after each attempt and verify the finite materialized shape for both components.

No production code changes, no new test file, and no new top-level test function.

## Verification boundary

Test changes are pending execution. Do not claim gofmt, focused/full tests, or coverage passed without actual Go command output. Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.
