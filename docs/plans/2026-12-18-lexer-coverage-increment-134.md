# Lexer whitespace and comment terminator matrix — increment 134 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L134-01 | Audit existing trivia tests and identify missing per-byte assertions | Completed | Existing coverage has a combined whitespace stream and selected comment terminators; it does not independently assert every PostScript whitespace byte as a token separator |
| L134-02 | Expand the existing TestLexAllWhitespaceAndCommentLineEndings into a table-driven matrix | Completed | NUL, TAB, LF, FF, CR, and SPACE each independently separate adjacent tokens; offsets and line/column positions are asserted |
| L134-03 | Verify non-whitespace near-misses are not silently skipped | Completed | VT, DEL, and high bytes are tested as ordinary name bytes rather than whitespace |
| L134-04 | Keep tests grouped in lexer/lexer_test.go | Completed | Extend the existing test function only; no new test file and no production change |
| L134-05 | Archive plan, status, log, and coverage note | Completed | Increment 134 recorded in development and Lexer/Parser coverage documents |
| L134-06 | Run gofmt, focused Lexer tests, full suite, and coverage gate | Pending | Record actual command output; CI failure does not block development |

## Verification boundary

The test and documentation changes are committed on main. Go CI Run `50298691215` (#1662), Job `155146907374`, completed with failure and returned no steps; log retrieval returned NOT_FOUND. Runner Diagnostic Run `50298691231` (#1276), Job `155146905295`, also completed with failure and no steps; log retrieval returned NOT_FOUND. Local clone remains blocked by GitHub DNS. gofmt, focused Lexer tests, `go test ./...`, and independent coverage profiles have not been executed. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
