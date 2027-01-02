# Empty arrays, shared cycle entries and staged reference validation — increment 111 — 2026-12-18

Branch: main
Baseline: 6db686067e1a20d54d3cd3d0f9d14b147cecb2fe
Scope: Combine empty arrays, multiple entries into one shared cyclic component, negative-reference validation, range validation and retry.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P111-01 | Inspect Type 9 reference validation and path restoration | Completed | Confirm negative and range checks precede recursion |
| P111-02 | Add empty-array sibling and two root entries into one shared two-node SCC | Implemented, pending execution | Empty array remains empty; both entries expand finitely |
| P111-03 | Trigger negative-offset SyntaxError | Implemented, pending execution | Exact error and caller map unchanged |
| P111-04 | Repair offset to out-of-range and trigger range SyntaxError | Implemented, pending execution | Exact range error and caller map unchanged |
| P111-05 | Repair same object to integer 53 and retry | Implemented, pending execution | Same graph/map succeeds; empty array, two cycle entries and atom are correct |
| P111-06 | Reuse existing Parser test file/function and archive increment | Completed | No new test file or top-level test |
| P111-07 | Execute gofmt, focused/full tests and coverage | Pending | Requires actual Go command output |

## Implementation

Extend TestBinaryObjectNodeRestoresReferencePathAfterChildFailure in parser/parser_test.go. The root contains an empty array, two separate entries into the same two-node strongly connected component, and a final Type 9 object with a negative offset. First assert negative-offset rejection and caller map preservation. Change the same object to an out-of-range offset and assert range rejection plus map preservation. Finally replace it with integer 53 and retry using the same graph and map; assert the empty array, both finite SCC expansions, the integer and exact caller-map preservation.

No production code changes, no new test file, and no new top-level test function.

## Verification boundary

Test changes are pending execution. Do not claim gofmt, focused/full tests, or coverage passed without actual Go command output. Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.
