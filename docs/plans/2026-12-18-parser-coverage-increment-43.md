# Parser BOS materialization failure cursor invariant — increment 43 — 2026-12-18

> Branch: main
> Scope: ensure a failed BOS materialization does not consume the parser's current token, regardless of whether the malformed record is a later top-level object or a nested referenced object.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P43-01 | Audit parseObject BOS cursor commit point | Completed | p.pos advances only after every declared top-level object materializes |
| P43-02 | Cover malformed later top-level atom | Completed | Earlier valid object does not cause cursor consumption |
| P43-03 | Cover malformed nested referenced atom | Completed | Failure deep in a referenced array leaves cursor unchanged |
| P43-04 | Cover malformed later top-level array reference | Completed | Later range validation failure leaves cursor unchanged |
| P43-05 | Assert SyntaxError type and BOS source position | Completed | All cases check error type and position |
| P43-06 | Keep tests consolidated | Completed | Reuse parser/parser_test.go |
| P43-07 | Run Parser tests and generate coverprofile | Pending | Requires a functioning Go runner or local Go execution |
| P43-08 | Archive plan and rolling records | Completed | Increment 43 recorded |

## Verification boundary

The regression test and plan are committed on main. Go tests and coverprofile have not run. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.

## Next increment

Continue auditing Parser state invariants on malformed composite and BOS paths. Once a runner is available, run the focused tests, full package tests, fuzz seeds, and statement coverprofile; do not infer coverage from test count.
