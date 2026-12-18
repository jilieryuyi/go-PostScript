# Mixed delimiter source diagnostics — increment 121 — 2026-12-18

Branch: main
Baseline: increment 120 documentation commit `1f6addd38b14bfaad9678158c908368c87a40076`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P121-01 | Audit ParseSource mixed-delimiter diagnostics | Completed | Direct Parser tests cover mismatches; public source integration matrix is absent |
| P121-02 | Add source-level mismatch cases for Array, Procedure and Dictionary | Completed | Assert nil Program, exact SyntaxError position and mismatched delimiter message |
| P121-03 | Reuse TestParseSourceEndToEnd | Completed | No new test file or top-level test |
| P121-04 | Run gofmt, focused Parser test, full suite and coverage gate | Pending | Requires actual Go command output |

## Rationale

The parser's composite routines explicitly reject all three closing delimiters when the closer does not match. Existing tests exercise this with manually constructed token streams, but `ParseSource` does not verify that the real Lexer preserves the mismatched closer's source position and diagnostic for all three composite kinds. Add a compact source-level table to the existing end-to-end test.

## Implementation

Added a table-driven subtest inside `TestParseSourceEndToEnd` with three real-source mismatched delimiter cases: Array closed by `>>`, Procedure closed by `]`, and Dictionary closed by `}`. Each checks nil Program, `*SyntaxError`, exact closer position and diagnostic message. No new top-level test or test file was added.

Expected closer positions: `[1 >>` => offset 3 / column 4; `{ 1 ]` => offset 4 / column 5; `<< /key 1 }` => offset 10 / column 11.

## Verification boundary

Do not claim Go tests or coverage passed without actual execution output.

## CI result — increment 121

- Test commit: `ea9b5b7064094c6a1aa15b660fe987114aeda6cf`.
- Go CI Run `50295254662` (#1648), Job `155135255574`: completed / failure; `steps=null`.
- Runner Diagnostic Run `50295254492` (#1262), Job `155135254438`: completed / failure; `steps=null`.
- No step output was exposed; workflow failure does not establish whether Go tests ran or whether the change passed.
- Focused Parser test, gofmt, `go test ./...`, and Lexer / Parser coverage remain unexecuted; 100.0% remains unmeasured.
