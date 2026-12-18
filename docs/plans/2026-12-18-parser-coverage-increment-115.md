# ParseSource CRLF lexical error position — increment 115 — 2026-12-18

Branch: main
Baseline: 08963f95f33e42f472c3c800475dd4bebadab73b

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P115-01 | Audit ParseSource integration coverage for errors after comments and CRLF | Completed | Existing end-to-end test checks only an error at byte offset zero |
| P115-02 | Add a CRLF-prefixed lexical-error integration subtest | Completed | Assert nil Program, *lexer.LexError, offset 11, line 2, column 1, and stable message |
| P115-03 | Reuse existing TestParseSourceEndToEnd and parser/parser_test.go | Completed | No new test file or top-level test |
| P115-04 | Verify formatting and focused test | Pending | Requires actual Go command output |
| P115-05 | Run full suite and coverage gate | Pending | Record observed output only; no assumed coverage percentage |

## Rationale

The previous increment verified the lexical error contract at the beginning of the source. This increment exercises the public source-to-AST path after a comment terminated by CRLF, ensuring byte offsets and line/column accounting survive lexical-error propagation through ParseSource. This is a distinct integration boundary, not another assertion for the same input.

## Verification boundary

The expected byte offset is 11 (`% preface` plus CRLF), and CRLF advances the scanner to line 2, column 1. The test was checked by source review; no Go test command was executed. The available local Go toolchain is 1.23.2, while repository retrieval failed because github.com DNS could not be resolved. CI failures have not provided usable step logs. Do not claim Go tests or coverage passed without command output.


## CI result — increment 115

- Test commit: `83a52c7dd45613d9b7a0bdbcf29c06d7bd4c9ca0`.
- Go CI Run `50293860292` (#1642), Job `155130524809`: completed / failure; `steps=null`.
- Runner Diagnostic Run `50293860269` (#1256), Job `155130523737`: completed / failure; `steps=null`.
- No step output was available. The CI state does not establish whether tests executed or whether this change passed.
- Focused Parser test, repository-wide gofmt, `go test ./...`, and Lexer / Parser coverprofiles remain unexecuted. The 100.0% target remains unmeasured and unaccepted.
