# Composite-kind exact depth boundaries — increment 132 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P132-01 | Audit existing exact-depth tests for Array, Procedure, and Dictionary entry paths | Completed | Existing tests cover arrays and a mixed array/dictionary path, but do not independently assert all three root composite kinds at depth 1 |
| P132-02 | Add one table-driven Parser test for each root composite kind and mixed nesting | Completed | Array, Procedure, and Dictionary each accept at maxDepth 1; mixed Array→Procedure→Dictionary and Dictionary→Procedure→Array reject at depth 2 and accept at depth 3 |
| P132-03 | Assert exact rejection location, cursor rollback, and depth restoration | Completed | Rejections point to the third opener and leave parser cursor/depth at zero; successful parses consume EOF and restore depth |
| P132-04 | Keep tests grouped in Parser module | Completed | Extend parser/parser_test.go only; no new test file |
| P132-05 | Archive implementation, status, log, and coverage note | Completed | Increment 132 is linked from docs/DEVELOPMENT_PLAN.md and recorded in all progress documents |
| P132-06 | Run gofmt, focused tests, full suite, and independent coverage gate | Pending | Record only actual command output; CI failure does not block further development |

## Verification boundary

The test and documentation changes are committed on main. Go CI Run `50298040374` (#1659) completed with failure and its job returned an empty steps array; Runner Diagnostic Run `50298040220` (#1273) also failed without actionable output. A local clone attempt failed because github.com DNS resolution was unavailable. gofmt, focused tests, `go test ./...`, race, fuzz, vet, and independent Lexer / Parser coverage profiles have not been executed. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
