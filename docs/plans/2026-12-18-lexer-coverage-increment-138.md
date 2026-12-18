# Lexer ASCII85 adjacent-token and line-position matrix — increment 138 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L138-01 | Audit existing ASCII85 adjacent-token and whitespace tests | Completed | Existing non-empty adjacent strings and all-whitespace acceptance are retained; add empty-string and post-terminator position cases |
| L138-02 | Test empty ASCII85 strings adjacent to ordinary tokens and other ASCII85 strings | Completed | Empty payload produces String with empty value and exact source text; following token is not swallowed |
| L138-03 | Test following-token positions after ASCII85 terminators across CR, LF, CRLF | Completed | Exact byte offset, line, and column are asserted after line endings outside and inside encoded data |
| L138-04 | Reuse lexer/lexer_test.go | Completed | Extend existing module test file only; no new test file and no production code unless a reproducible defect is found |
| L138-05 | Archive plan, status, log, and coverage note | Completed | Increment 138 recorded in development and Lexer/Parser coverage documents |
| L138-06 | Run gofmt, focused Lexer tests, full suite, and coverage gate | Pending | Record actual command output; CI failure does not block development |

## Verification boundary

No Go command has been executed for this increment at planning time. Recent CI failures did not provide usable job steps or downloadable logs, and local checkout was blocked by GitHub DNS. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.

## Verification update

Go CI Run 50299988332 (#1667), Job 155151304968, completed with failure and returned no steps. Runner Diagnostic Run 50299988240 (#1281), Job 155151303278, also completed with failure and no steps. The test commit under CI was 2a3f34802494e38fea1d90edf0d19d21efc95061. Log retrieval is unavailable because both jobs returned no logs_url / steps. Local checkout remains blocked by GitHub DNS. gofmt, focused Lexer tests, go test ./..., and independent coverage profiles have not been executed. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
