# Parser mixed composite failure rollback — increment 149 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P149-01 | Audit existing mixed-tree and rollback coverage | Completed | Avoid duplicating same-kind rollback and depth-boundary matrices |
| P149-02 | Add mixed Array → Procedure → Dictionary → Array failure fixture | Completed | Deep mismatched ProcedureEnd reports exact token position |
| P149-03 | Verify whole Parse rollback across every enclosing composite | Completed | Cursor and depth return to zero |
| P149-04 | Verify cached Parse failure stability | Completed | Repeated Parse returns identical error and unchanged parser state |
| P149-05 | Reuse parser/parser_test.go and archive plan/status/log/coverage | In progress | No new test files or production changes |
| P149-06 | Run gofmt, focused tests, full suite, race/vet, coverage | Pending | Record only actual command outcomes |

## Implementation

Added TestParseMixedCompositeFailureRollsBackAndCachesError. The source nests an Array, Procedure, Dictionary, and Array, then presents a ProcedureEnd while the innermost Array is still open. The test checks exact SyntaxError position/message, rollback through all enclosing composite parsers to top-level cursor zero, depth restoration, and stable cached error identity/state on repeated Parse.

Existing tests already cover individual composite depth guards, same-kind nested rollback, and successful mixed-tree order. This increment adds the cross-kind whole-Parse failure/caching combination rather than duplicating those matrices.

Test is colocated in parser/parser_test.go. No production code changes and no new test files.

## Verification

gofmt and Go test commands have not been executed in this environment. CI Runner failures without usable step logs do not prove a source-test failure. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
