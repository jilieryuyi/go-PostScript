# Lexer binary-token error recovery boundaries — increment 142 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L142-01 | Audit binary token scanners for error paths that consume introducers, headers, and payload bytes | Completed | Distinguish bytes consumed before each validation error |
| L142-02 | Cover invalid boolean payload recovery through the next token | Completed | Next() returns the trailing Name at the exact byte offset |
| L142-03 | Cover unresolved system-name, invalid fixed-point header, and unsupported encoded user-name recovery | Completed | Each error preserves a deterministic next scanner position |
| L142-04 | Reuse lexer/lexer_test.go; avoid a new test file | Completed | One grouped binary-token recovery test |
| L142-05 | Archive plan, status, development log, and coverage notes | Completed | All repository tracking documents updated |
| L142-06 | Run gofmt, focused tests, full suite, and coverage gate | Pending | Record only actual command results |

## Scope

This increment adds regression coverage only. It does not change production scanner behavior. The cases assert that a malformed binary token reports a LexError at its introducer while a subsequent Next() call resumes at the scanner's actual consumed offset.

## Verification boundary

The test has been committed to main. Go formatting, focused test execution, `go test ./...`, race/vet checks, and coverprofiles have not been executed in this environment. CI failures without usable job steps/logs are infrastructure evidence only and do not establish a source-test failure. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
