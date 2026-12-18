# Parser top-level cursor invariants — increment 144 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P144-01 | Audit top-level Parse traversal, token-stream boundary tests, and existing cached-error tests | Completed | Identify cursor behavior for missing EOF, trailing tokens, composite rollback, and object failure |
| P144-02 | Extend token-stream boundary matrix with expected cursor positions | Completed | Missing EOF / trailing-after-EOF consume only their valid prefix; failed composites roll back |
| P144-03 | Cover a valid top-level prefix followed by Illegal token | Completed | Parse returns nil Program and SyntaxError at the failing token; cursor remains on that token |
| P144-04 | Verify repeated Parse returns identical cached error and leaves cursor unchanged | Completed | Error identity and cursor are stable |
| P144-05 | Reuse parser/parser_test.go; archive plan, status, log, and coverage note | In progress | No new test file |
| P144-06 | Run gofmt, focused Parser tests, full suite, race/vet, and coverage gate | Pending | Record only actual command results |

## Findings

The top-level parser consumes successfully parsed atoms before the failing token. Composite parsers deliberately roll back their cursor to the opening delimiter when a child fails. EOF boundary errors have distinct cursor outcomes: a missing EOF leaves the cursor at the end of the stream, while tokens after EOF leaves it immediately after the first EOF token.

The new regression tests document these observable invariants and ensure sync.Once error caching does not advance the cursor on subsequent Parse calls.

## Scope

Test-only change. No production parser behavior is modified.

## Verification boundary

Tests have been committed to main. gofmt and Go test commands have not been executed in this environment. CI failures without usable step/log data do not establish source-test failure. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
