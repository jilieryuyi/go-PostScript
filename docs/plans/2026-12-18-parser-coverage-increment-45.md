# Parser EOF terminal-token invariant — increment 45 — 2026-12-18

> Branch: main
> Scope: reject any token after the first EOF token and report the EOF token's source position.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P45-01 | Audit parse() EOF handling | Completed | EOF is consumed, then trailing token presence is rejected |
| P45-02 | Confirm existing missing-EOF coverage | Completed | Existing TestParseMissingEOFReportsEndPosition covers absent EOF |
| P45-03 | Add trailing-token-after-EOF regression | Completed | Valid token + EOF + extra token returns nil Program and SyntaxError |
| P45-04 | Assert exact diagnostic message and EOF position | Completed | Error points to EOF, not the trailing token |
| P45-05 | Keep Parser tests consolidated | Completed | Reuse parser/parser_test.go |
| P45-06 | Run Parser tests and generate coverprofile | Pending | Requires working Go execution runner |
| P45-07 | Archive plan and rolling records | Completed | Increment 45 recorded |

## Verification boundary

Test and plan are committed on main. Go tests and coverprofile have not run. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.

## Next increment

Continue auditing parser-level stream invariants and diagnostic positions. CI runner allocation failures do not block further source review or test additions.
