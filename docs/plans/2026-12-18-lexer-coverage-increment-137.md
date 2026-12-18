# Lexer ASCII85 terminator and EOF boundaries — increment 137 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L137-01 | Audit existing ASCII85 terminator, adjacent-token, and error-position coverage | Completed | Avoid duplicating tuple, whitespace, and adjacent-token matrices |
| L137-02 | Add EOF / near-terminator boundary cases | Completed | Distinguish missing terminator, lone trailing tilde, and non-terminating tilde sequence |
| L137-03 | Verify incremental Next behavior and exact opening-delimiter position after CRLF | Completed | Prefix token is returned first; subsequent error is stable and points to exact opening position |
| L137-04 | Reuse lexer/lexer_test.go and existing test grouping | Completed | No new test file; no production change unless a reproducible scanner defect is found |
| L137-05 | Archive plan, status, log, and coverage note | Completed | Increment 137 recorded in development and Lexer/Parser coverage documents |
| L137-06 | Run gofmt, focused Lexer tests, full suite, and coverage gate | Pending | Record actual command output; CI failure does not block development |

## Verification boundary

No Go command has been executed for this increment at planning time. CI failures from recent increments did not provide usable job steps or downloadable logs, and local checkout was blocked by GitHub DNS. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.

## Verification update

Go CI Run 50299693874 (#1666), Job 155150292908, completed with failure and returned no steps; log retrieval returned NOT_FOUND. Runner Diagnostic Run 50299693853 (#1280), Job 155150291929, also completed with failure and no steps; log retrieval returned NOT_FOUND. Both workflows targeted test commit e7827c9436f8a2f4128f953fa4b976df9e0884bd. Local checkout remains blocked by GitHub DNS. gofmt, focused Lexer tests, go test ./..., and independent coverage profiles have not been executed. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
