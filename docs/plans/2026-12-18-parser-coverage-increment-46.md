# Parser EOF cursor and cached-failure invariant — increment 46 — 2026-12-18

> Branch: main
> Scope: strengthen the trailing-token-after-EOF regression with parser cursor and Parse cache assertions.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P46-01 | Review existing EOF and Parse cache coverage | Completed | Existing missing-EOF, trailing-token and concurrent cached-failure tests identified |
| P46-02 | Make EOF and trailing-token source positions distinct | Completed | Diagnostic position assertion proves the EOF token is selected |
| P46-03 | Assert cursor stops immediately after EOF | Completed | Parser cursor remains at index 2 despite trailing input |
| P46-04 | Assert repeated Parse returns the same cached error | Completed | Repeated call returns identical error object |
| P46-05 | Assert cached failure does not advance cursor | Completed | Cursor remains at index 2 after repeated call |
| P46-06 | Keep tests consolidated | Completed | Existing parser/parser_test.go extended; no new test file |
| P46-07 | Run Parser tests and generate coverprofile | Pending | Requires working Go execution runner |
| P46-08 | Archive plan and rolling records | Completed | Increment 46 recorded |

## Verification boundary

Changes are committed on main. Go tests and coverprofile have not run. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.

## Next increment

Continue auditing Parser source invariants and add non-redundant tests for uncovered branches. CI runner allocation failures do not block development.
