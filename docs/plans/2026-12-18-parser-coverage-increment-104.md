# Restore multiple nested caller-owned path marks — increment 104 — 2026-12-18

Branch: main
Baseline: ee2274adaedf34944871d11acc83681157accbe0
Scope: nested Parser binary-array recursion path-map ownership.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P104-01 | Review increment 103 coverage for single-frame false mark restoration | Completed | Identify missing multi-frame nested ownership case |
| P104-02 | Seed false marks for root and nested array frames plus unrelated true/false entries | Implemented, pending execution | Fixture distinguishes frame-owned and unrelated caller state |
| P104-03 | Trigger failure in a deepest-level later sibling | Implemented, pending execution | Every active frame restores its original false mark |
| P104-04 | Verify unrelated caller marks remain unchanged | Implemented, pending execution | Exact map equality by key presence and boolean value |
| P104-05 | Repair deepest sibling and retry with the same map | Implemented, pending execution | Both nested false marks and unrelated marks remain unchanged |
| P104-06 | Reuse existing Parser test function and file | Completed | No new test file or top-level test function |
| P104-07 | Archive plan, log, status and coverage record | Completed | Increment artifacts committed on main |
| P104-08 | Execute gofmt, focused/full tests and coverage | Pending | Requires actual Go command output |

## Rationale

Increment 103 covered a caller-owned false mark on a single recursive array frame. It did not prove that multiple nested frames each restore their own pre-existing false entries when a failure propagates through several deferred cleanup functions. This increment also checks unrelated true and false entries so cleanup cannot silently mutate caller state outside the active recursion path.

## Implementation

Extend the existing TestBinaryObjectNodeRestoresReferencePathAfterChildFailure in parser/parser_test.go. The object graph enters root index 0, then nested array index 1, processes a valid integer, and fails on a later malformed integer. The caller path map begins with {0:false, 1:false, 77:true, 78:false}. Assert exact key/value preservation after failure. Repair the deepest sibling to integer 31, retry with the same map, and assert exact map preservation plus the nested AST values 29 and 31.

No production code changes, no new test file, and no new top-level test function.

## Verification boundary

Test changes are pending execution. Do not claim gofmt, focused/full tests, or coverage passed without actual command output. Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.
