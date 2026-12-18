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

No Go command has been executed for this increment at planning time. GitHub CI jobs have recently failed without usable steps, and local checkout has been blocked by GitHub DNS. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
