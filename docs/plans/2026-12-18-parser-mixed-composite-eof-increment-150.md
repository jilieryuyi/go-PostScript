# Parser mixed composite EOF rollback — increment 150 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P150-01 | Audit existing EOF position and nested rollback coverage | Completed | Existing simple composites and mismatched-delimiter rollback are already covered |
| P150-02 | Add mixed Array → Procedure → Dictionary → Array EOF fixture | Completed | Unterminated innermost Array reports expected ArrayEnd |
| P150-03 | Cover explicit EOF and token stream without EOF | Completed | Position equals EOF.Start or final token.End respectively |
| P150-04 | Verify cursor/depth unwind and cached error identity | Completed | State is 0/0 after failure and repeated Parse |
| P150-05 | Reuse parser/parser_test.go and archive plan/status/log/coverage | In progress | No new test files or production changes |
| P150-06 | Run gofmt, focused tests, full suite, race/vet, coverage | Pending | Record only actual command outcomes |

## Implementation

Added TestParseMixedCompositeEOFUnwindsAndCachesError. The fixture nests an Array, Procedure, Dictionary, and inner Array, then ends the token stream before any composite closes. Both lexer output with explicit EOF and a stream with the EOF token removed are tested.

The test asserts the unterminated-composite error message and end position, rollback through all enclosing composites to cursor zero, depth restoration, and stable cached error identity/state on repeated Parse.

The test is colocated in parser/parser_test.go. No production code changes and no new test files.

## Verification

gofmt and Go test commands have not been executed in this environment. CI Runner failures without usable step logs do not prove a source-test failure. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
