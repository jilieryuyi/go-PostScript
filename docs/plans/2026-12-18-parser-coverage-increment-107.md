# Mixed empty and shared-cycle references with depth retry — increment 107 — 2026-12-18

Branch: main
Baseline: 077230399d094910d17155ec13916e91746b4053
Scope: Parser binary object sequence traversal for empty arrays, nested aliases to a shared cycle, and depth-limit retry.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P107-01 | Inspect binary array range/depth/cycle ordering and existing shared-cycle regression | Completed | Avoid duplicate scenarios; preserve current validation semantics |
| P107-02 | Add an empty-array sibling beside nested references to a shared self-cycle | Implemented, pending execution | Empty array remains empty; all aliases close finitely |
| P107-03 | Trigger depth rejection while traversing a nested shared-cycle alias | Implemented, pending execution | Expected nesting-depth SyntaxError |
| P107-04 | Preserve caller-owned true/false path entries after depth failure | Implemented, pending execution | Exact key presence and values unchanged |
| P107-05 | Raise only maxDepth and retry same graph/map | Implemented, pending execution | Direct and wrapped references materialize independently |
| P107-06 | Reuse existing Parser test file/function and archive increment | Completed | No new test file or top-level test function |
| P107-07 | Execute gofmt, focused/full tests and coverage | Pending | Requires actual Go command output |

## Implementation

Extend TestBinaryObjectNodeRestoresReferencePathAfterChildFailure in parser/parser_test.go. The root contains an empty-array sibling, two wrappers pointing to the same self-cyclic array, and a direct reference to that cycle. A maxDepth of 3 rejects the cycle-closing node reached through a wrapper. Assert the exact caller-owned path map (one true and one false entry) is restored. Retry the same graph and map with maxDepth 4; verify the empty array stays empty and all three cycle paths close finitely.

No production code changes, no new test file, and no new top-level test function.

## Verification boundary

Test changes are pending execution. Do not claim gofmt, focused/full tests, or coverage passed without actual command output. Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.
