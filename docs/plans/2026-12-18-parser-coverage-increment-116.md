# ParseSource syntax error contract — increment 116 — 2026-12-18

Branch: main
Baseline: 4a2e85d0652bf640fb1dd3e36f5cbf339d2ff77f

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P116-01 | Audit existing ParseSource syntax-error integration case | Completed | Existing case checks only the concrete error type for an unterminated array |
| P116-02 | Assert exact syntax error position and message | Completed | Assert *SyntaxError, offset 2, line 1, column 3, and exact unterminated-composite message |
| P116-03 | Reuse existing TestParseSourceEndToEnd | Completed | No new test file or top-level test |
| P116-04 | Verify formatting and focused Parser test | Pending | Requires actual Go command output |
| P116-05 | Run full suite and independent coverage gate | Pending | Record actual results only; no assumed coverage percentage |

## Rationale

Increments 114–115 strengthened the public ParseSource lexical-error contract. Its syntax-error subtest still checked only the error type. This increment closes that distinct API contract gap by checking the parser's end-of-input location and stable diagnostic for an unterminated array. It does not duplicate the CRLF lexical-error case.

## Verification boundary

The input `[1` ends at byte offset 2, line 1, column 3; the expected diagnostic is `unterminated composite; expected ]`. This expectation was checked against `parseComposite` and `endPosition` source behavior. Local Go toolchain is available (1.23.2), but repository retrieval failed because github.com DNS could not be resolved. CI jobs have not exposed usable step logs. Do not claim Go tests or coverage passed without actual command output.
