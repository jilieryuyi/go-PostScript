# Lexer ASCII85 name, string, whitespace, and EOF boundaries — increment 140 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L140-01 | Audit ASCII85, name, string, whitespace, and EOF coverage | Completed | Add non-overlapping adjacency and state-boundary cases |
| L140-02 | Test ASCII85 adjacent to LiteralName and ImmediatelyEvaluatedName | Completed | Assert kinds, values, source text, Start and End positions |
| L140-03 | Test ASCII85 adjacent to ordinary and hexadecimal strings | Completed | Distinguish String tokens and preserve exact source spans |
| L140-04 | Test mixed whitespace/comments and stable repeated EOF after ASCII85 | Completed | Cover CR/LF/CRLF and repeated Next calls after EOF |
| L140-05 | Reuse lexer/lexer_test.go and archive plan/status/log/coverage | Completed | No new test files |
| L140-06 | Run gofmt, focused Lexer tests, full suite, and coverage gate | Pending | Record only actual command results |

## Verification boundary

No Go command has been executed for this increment at planning time. CI failures without usable job steps/logs do not establish source-test failures. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.

## Review note

A manual source-span audit corrected the expected end column for the seven-byte `//after` name from 7 to 8. Correction commit: `465e193419cb0434d8126af64e76faba4e30a003`.

## Verification update

Go CI Run 50300763501 (#1671), Job 155153902238, and Runner Diagnostic Run 50300763576 (#1285), Job 155153902383, both completed with failure but returned no steps and no logs_url. Both workflows target test commit `465e193419cb0434d8126af64e76faba4e30a003`. This does not establish a Go test failure. Local checkout / Go command execution is unavailable in this session; gofmt, focused tests, `go test ./...`, and coverprofiles were not executed.

Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.

