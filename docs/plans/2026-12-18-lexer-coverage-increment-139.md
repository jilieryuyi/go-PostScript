# Lexer ASCII85 composite delimiters and comment boundaries — increment 139 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L139-01 | Audit existing ASCII85, delimiter, and comment tests | Completed | Add only combinations not already covered |
| L139-02 | Test ASCII85 terminator immediately followed by array, procedure, and dictionary delimiters | Completed | Assert token kinds, raw text, offsets, line, and column |
| L139-03 | Test ASCII85 followed by comments with LF, CR, and CRLF endings | Completed | Assert comment is skipped and next token position is exact |
| L139-04 | Test repeated Next calls preserve ASCII85 / following-token boundaries | Completed | Compare incremental Next output with All output |
| L139-05 | Reuse lexer/lexer_test.go and archive all development records | Completed | No new test file; update plan, status, log, and coverage note |
| L139-06 | Run gofmt, focused tests, full suite, and coverage gate | Pending | Record only commands actually executed |

## Verification boundary

No Go command has been executed for this increment at planning time. CI failures with missing steps/logs and local GitHub DNS failures are recorded separately; they do not establish source-test failures. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
