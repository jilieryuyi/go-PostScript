# ParseSource lexical failure atomicity — increment 143 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P143-01 | Audit ParseSource lex-then-parse boundary and existing integration tests | Completed | Confirm All() must finish before parser construction |
| P143-02 | Cover lexical failure after valid top-level objects | Completed | ParseSource returns nil Program and the original LexError |
| P143-03 | Assert exact byte offset, line, column, and lexical message | Completed | Error points to the unterminated string opener |
| P143-04 | Reuse TestParseSourceEndToEnd in parser/parser_test.go | Completed | No new test file or top-level test |
| P143-05 | Archive plan, status, development log, and coverage note | In progress | All repository tracking documents updated |
| P143-06 | Run gofmt, focused Parser test, full suite, and independent coverage gate | Pending | Record only observed command results |

## Finding

ParseSourceWithSystemNameResolver calls Lexer.All() before constructing a Parser. The public source API therefore must not expose a partial AST if a later lexical construct fails, even when earlier top-level objects were valid. The new regression case exercises that boundary.

## Scope

Test-only change. No production behavior is modified.

## Verification boundary

The test has been committed to main. gofmt, focused tests, full suite, race/vet checks, and coverprofiles have not been executed in this environment. CI failures without usable steps/logs do not establish source-test failure. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
