# Parser illegal token before EOF — increment 151 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P151-01 | Audit existing top-level illegal-token and nested EOF tests | Completed | Existing tests cover top-level failure and EOF truncation separately |
| P151-02 | Add mixed Array → Procedure → Dictionary → Array illegal-token fixture followed by EOF | Completed | Illegal token, not EOF, owns the error |
| P151-03 | Assert exact illegal-token error position and message | Completed | Position equals Illegal.Start; message is "illegal token" |
| P151-04 | Verify full nested rollback and depth restoration | Completed | Cursor and depth return to zero |
| P151-05 | Verify cached error identity on repeated Parse | Completed | Same error object; parser state remains 0/0 |
| P151-06 | Reuse parser/parser_test.go and archive plan/status/log/coverage | In progress | No new test files or production changes |
| P151-07 | Run gofmt, focused tests, full suite, race/vet, coverage | Pending | Record only actual command outcomes |

## Implementation

Added TestParseMixedCompositeIllegalTokenBeforeEOFUnwindsAndCachesError. A manually constructed token stream nests Array → Procedure → Dictionary → Array, then supplies an Illegal token followed by EOF. The regression ensures the earlier Illegal token is reported rather than the later EOF, with exact position and message. It also checks rollback across all composite frames, depth restoration, and cached error identity/state on repeated Parse.

Test is colocated in parser/parser_test.go. No production code changes and no new test files.

## Verification

gofmt and Go test commands have not been executed in this environment. CI Runner failures without usable step logs do not prove a source-test failure. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
