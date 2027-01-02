# Parser atom source/value consistency — increment 146 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P146-01 | Audit Token.Text contract and parser atom preservation | Completed | Text is original source spelling; Value is decoded/typed semantic value |
| P146-02 | Extend all-atom parser regression cases | Completed | Cover numeric, executable/literal/immediately-evaluated names, empty literal name, escaped name, and strings |
| P146-03 | Assert Text matches exact source span | Completed | Every atom Text equals source[Start.Offset:End.Offset] and offsets are in bounds |
| P146-04 | Assert typed/decoded Value and executable flag | Completed | Expected values and execution flags match each token kind |
| P146-05 | Reuse parser/parser_test.go and archive plan/status/log/coverage | In progress | No new test file or production changes |
| P146-06 | Run gofmt, focused tests, full suite, race/vet, and coverage | Pending | Record actual execution only |

## Findings and implementation

lexer.Token explicitly defines Text as the original source spelling and Value as the decoded string data or parsed numeric value. Therefore Text must not be compared directly with Value. The existing TestParseAllAtomKinds now verifies this distinction through source spellings and semantic values, including an escaped name (/a#20b -> a b) and escaped string source spelling versus decoded newline value.

The test also verifies each token's source span is in bounds and that the exact source slice equals Token.Text. Parser AST nodes must preserve token kind, text, value, and executable classification.

Test-only change; no production parser or lexer code modified.

## Verification boundary

gofmt and Go test commands have not been executed in this environment. CI failures without usable step/log data do not establish source-test failure. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.

## Fixture correction

The escaped-string fixture was corrected to use one PostScript backslash before `n`, so the source spelling is `(a\\nb)` and the decoded value contains an actual newline. Follow-up commit: 075c054773fc96923c868830f41a8b6102184dcb.
