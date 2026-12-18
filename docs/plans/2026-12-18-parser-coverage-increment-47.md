# Parser cached-success cursor invariant — increment 47 — 2026-12-18

> Branch: main
> Scope: verify concurrent and repeated successful Parse calls share one cached Program without re-consuming the token stream.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P47-01 | Audit successful Parse cache coverage | Completed | Existing concurrency test shares Program pointer but did not assert cursor state |
| P47-02 | Assert cursor reaches end after concurrent success | Completed | p.pos equals len(tokens) after all concurrent callers return |
| P47-03 | Assert repeated sequential Parse returns same Program | Completed | Returned pointer equals the concurrently cached Program |
| P47-04 | Assert repeated success does not move cursor | Completed | Cursor remains at end of stream |
| P47-05 | Keep tests consolidated | Completed | Existing parser/parser_test.go extended; no new file |
| P47-06 | Run Parser tests and generate coverprofile | Pending | Requires working Go execution runner |
| P47-07 | Archive plan and rolling records | Completed | Increment 47 recorded |

## Verification boundary

Changes are committed on main. Go tests and coverprofile have not run. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.

## Next increment

Continue reviewing parser state/cache and AST invariants. CI runner allocation failures do not block source review or regression-test development.
