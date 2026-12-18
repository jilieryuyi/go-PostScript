# Restore caller path state after cycle depth rejection — increment 105 — 2026-12-18

Branch: main
Baseline: 0012302f5a38b91953c81405d3f68b1a44ef0cc5
Scope: Parser BOS cycle-closing depth boundary and path-map ownership.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P105-01 | Review cycle detection and max-depth check ordering | Completed | Depth guard is evaluated before cycle closure |
| P105-02 | Construct a two-array mutual cycle with caller-owned false marks on both active frames | Implemented, pending execution | Both marks are overwritten only while recursion is active |
| P105-03 | Reject cycle closure at depth 3 with maxDepth 2 | Implemented, pending execution | Exact SyntaxError message is asserted |
| P105-04 | Verify all caller-owned true/false entries and key presence after unwind | Implemented, pending execution | Exact map contents preserved |
| P105-05 | Retry same graph and same map with maxDepth 3 | Implemented, pending execution | Cycle closes finitely and caller map remains unchanged |
| P105-06 | Reuse existing Parser test function and file | Completed | No new test file or top-level test function |
| P105-07 | Archive plan, log, status and coverage record | Completed | Increment artifacts committed on main |
| P105-08 | Execute gofmt, focused/full tests and coverage | Pending | Requires actual Go command output |

## Rationale

binaryObjectNode checks the composite depth limit before checking whether the current array closes a cycle. A cycle-closing node can therefore return a depth error while multiple ancestor frames are still active. This regression verifies deferred cleanup restores caller-owned false entries at each frame, preserves unrelated true/false entries, and allows a retry with a larger limit using the same path map.

## Implementation

Extend TestBinaryObjectNodeRestoresReferencePathAfterChildFailure in parser/parser_test.go with a two-array mutual cycle (0 -> 1 -> 0). Seed the caller path map with {0:false, 1:false, 90:true, 91:false}. Starting at depth 1, maxDepth 2 rejects the cycle-closing node at depth 3. Assert the exact SyntaxError and exact map state. Retry with maxDepth 3 using the same map; assert finite cycle closure and unchanged map state.

No production code changes, no new test file, and no new top-level test function.

## Verification boundary

Test changes are pending execution. Do not claim gofmt, focused/full tests, or coverage passed without actual command output. Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.
