# Isolate repeated shared-cycle sibling expansion — increment 106 — 2026-12-18

Branch: main
Baseline: 45c1715e20a5538fa99926b9c8a81bd43498e706
Scope: Parser binary object sequence sibling traversal over a shared cyclic descendant.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P106-01 | Inspect existing cycle/sibling failure regression and identify shared-descendant gap | Completed | Distinguish repeated reference to the same cyclic subgraph from independent cycles |
| P106-02 | Add two sibling arrays that both reach the same self-cyclic descendant | Implemented, pending execution | Each sibling independently materializes its own finite cycle closure |
| P106-03 | Add a malformed later sibling after both cyclic branches finish | Implemented, pending execution | Error unwinds all transient path marks |
| P106-04 | Repair the final sibling and retry with the same path map | Implemented, pending execution | Both shared-cycle siblings re-expand; final integer is 37 |
| P106-05 | Reuse existing Parser test function/file | Completed | No new test file or top-level test function |
| P106-06 | Archive plan, log, status and coverage record | Completed | Increment artifacts committed on main |
| P106-07 | Execute gofmt, focused/full tests and coverage | Pending | Requires actual Go command output |

## Rationale

Previous regressions cover a completed cycle followed by a failing sibling and nested cycle depth rejection. They do not cover two distinct siblings that both traverse the same cyclic descendant before a later sibling fails. A stale path mark from the first sibling could incorrectly truncate or otherwise alter the second expansion. This increment makes that sharing explicit.

## Implementation

Extend TestBinaryObjectNodeRestoresReferencePathAfterChildFailure in parser/parser_test.go. Root object 0 references siblings 1, 2, and 3. Sibling 1 references itself; sibling 2 references sibling 1, so both siblings traverse the same cyclic descendant. Sibling 3 initially has a malformed integer payload. Assert failure and an empty transient path map. Repair sibling 3 to integer 37, retry with the same map, assert both cycle branches independently close finitely, the final integer is 37, and no path marks leak.

No production code changes, no new test file, and no new top-level test function.

## Verification boundary

Test changes are pending execution. Do not claim gofmt, focused/full tests, or coverage passed without actual command output. Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.
