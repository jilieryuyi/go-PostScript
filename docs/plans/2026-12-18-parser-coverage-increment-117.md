# ParseSource unterminated dictionary contract — increment 117 — 2026-12-18

Branch: main
Baseline: increment 116 documentation commit `4324e38361aca33f9c62ce7df53c5ab022d31db8`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P117-01 | Audit source-level dictionary EOF coverage | Completed | Existing direct parser tests cover dictionary EOF, but ParseSource integration case is absent |
| P117-02 | Add unterminated dictionary ParseSource subtest | Completed | Assert nil Program, *SyntaxError, exact EOF position and message |
| P117-03 | Reuse TestParseSourceEndToEnd | Completed | No new test file or top-level test |
| P117-04 | Verify formatting and focused Parser test | Pending | Requires actual Go command output |
| P117-05 | Run full suite and independent coverage gate | Pending | Record actual results only; no assumed coverage percentage |

## Rationale

The existing Parser unit tests exercise dictionary EOF handling with synthetic token streams. The public ParseSource end-to-end test does not exercise that branch using real PostScript source. Add one integration case for `<< /key 1` to verify dictionary EOF diagnostics and position through the lexer-to-parser boundary.

Expected EOF position: byte offset 9, line 1, column 10. Expected message: `unterminated dictionary; expected >>`.

## Implementation

Added an end-to-end subtest to `parser/parser_test.go` for `ParseSource([]byte(\"<< /key 1\"))`. It asserts nil Program, `*SyntaxError`, `Offset:9, Line:1, Column:10`, and the exact unterminated-dictionary message. No new test file or top-level test was introduced.

## Verification boundary

Do not claim tests or coverage passed without actual Go command output. CI jobs have recently failed without exposing step logs; repository retrieval has also encountered DNS failures.

## CI result — increment 117

- Test commit: `d5b07749278c481ccf80ccc55600153c0b8d2853`.
- Runner Diagnostic Run `50294328329` (#1258), Job `155132084161`: completed / failure; `steps=null`.
- Go CI Run `50294328508` (#1644), Job `155132085060`: completed / failure; `steps=null`.
- No step output was exposed, so the workflow status alone does not establish whether Go tests ran or whether this change passed.
- Focused Parser test, gofmt, `go test ./...`, and Lexer / Parser coverage remain unexecuted; 100.0% is unmeasured.
