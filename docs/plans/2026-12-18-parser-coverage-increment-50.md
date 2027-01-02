# Parser cursor and end-position helper boundaries — increment 50 — 2026-12-18

> Branch: main
> Scope: explicitly cover current() cursor bounds and endPosition() fallback behavior.
> Test organization: extend parser/parser_test.go only.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P50-01 | Audit current() and endPosition() branches | Completed | Negative, in-range, end, beyond-end and empty-token cases |
| P50-02 | Cover current() nil receiver and cursor bounds | Completed | Nil receiver returns zero token/false; negative and out-of-range return false |
| P50-03 | Cover endPosition() selection rules | Completed | In-range uses next token Start; invalid cursor uses last token End; empty stream returns zero position |
| P50-04 | Assert helper calls do not mutate cursor | Completed | Each table case checks original pos is preserved |
| P50-05 | Keep parser tests consolidated | Completed | Existing parser/parser_test.go extended |
| P50-06 | Run Parser tests and collect coverage | Pending | Requires working Go test runner |
| P50-07 | Archive plan and rolling records | Completed | Increment 50 recorded |

## Verification boundary

The new regression test and plan are committed to main. Go tests and coverage have not run. No coverage percentage is claimed.

## Next increment

Continue examining Lexer / Parser edge cases and keep all module tests in their existing test files. Runner allocation failures do not block development.
