# ParseSource unterminated procedure contract — increment 118 — 2026-12-18

Branch: main
Baseline: increment 117 documentation commit `4ffeb82b47951639edb4c5118ea7aed4698c5436`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P118-01 | Audit existing procedure EOF coverage | Completed | Synthetic-token Parser test exists; ParseSource source-level case is absent |
| P118-02 | Add unterminated procedure ParseSource subtest | Completed | Assert nil Program, *SyntaxError, exact EOF position and message |
| P118-03 | Reuse TestParseSourceEndToEnd | Completed | No new test file or top-level test |
| P118-04 | Verify formatting and focused Parser test | Pending | Requires actual Go command output |
| P118-05 | Run full suite and independent coverage gate | Pending | Record actual results only |

## Rationale

Add source-level coverage for the Procedure EOF branch using `{ 1`. Existing Parser tests exercise this error with synthetic tokens, but the public source-to-AST entry point has not checked the diagnostic and location for this input.

Expected EOF position: byte offset 3, line 1, column 4. Expected message: `unterminated composite; expected ProcedureEnd`.

## Implementation

Added an end-to-end subtest to `parser/parser_test.go` for `ParseSource([]byte(\"{ 1\"))`. It asserts nil Program, `*SyntaxError`, `Offset:3, Line:1, Column:4`, and `unterminated composite; expected ProcedureEnd`. No new test file or top-level test was introduced.

## Verification boundary

Do not claim tests or coverage passed without actual Go command output. CI jobs have recently failed without exposing step logs; repository retrieval has also encountered DNS failures.

## CI result — increment 118

- Test commit: `fa99f1f96bd3f2cddebff883bdb9989dbccca3ce`.
- Runner Diagnostic Run `50294548960` (#1259), Job `155132843617`: completed / failure; `steps=null`.
- Go CI Run `50294549202` (#1645), Job `155132844352`: completed / failure; `steps=null`.
- No step output was exposed; these failures do not establish whether Go tests ran or whether this change passed.
- Focused Parser test, gofmt, `go test ./...`, and Lexer / Parser coverage remain unexecuted; 100.0% remains unmeasured.
