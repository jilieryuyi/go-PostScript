# Composite-kind exact depth boundaries — increment 132 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P132-01 | Audit existing exact-depth tests for Array, Procedure, and Dictionary entry paths | Completed | Existing tests cover arrays and a mixed array/dictionary path, but do not independently assert all three root composite kinds at depth 1 |
| P132-02 | Add one table-driven Parser test for each root composite kind and mixed nesting | Planned | Array, Procedure, and Dictionary each accept at maxDepth 1; mixed Array→Procedure→Dictionary and Dictionary→Procedure→Array reject at depth 2 and accept at depth 3 |
| P132-03 | Assert exact rejection location, cursor rollback, and depth restoration | Planned | Rejections point to the third opener and leave parser cursor/depth at zero; successful parses consume EOF and restore depth |
| P132-04 | Keep tests grouped in Parser module | Planned | Extend parser/parser_test.go only; no new test file |
| P132-05 | Archive implementation, status, log, and coverage note | Planned | Increment 132 is linked from docs/DEVELOPMENT_PLAN.md and recorded in all progress documents |
| P132-06 | Run gofmt, focused tests, full suite, and independent coverage gate | Pending | Record only actual command output; CI failure does not block further development |

## Verification boundary

At planning time, no Go command has been executed for this increment. The latest Go CI and Runner Diagnostic runs for increment 131 both completed with failure and exposed no job steps; they do not establish whether Go tests ran. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
