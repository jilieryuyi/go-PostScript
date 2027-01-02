# Parser token-slice snapshot isolation — increment 48 — 2026-12-18

> Branch: main
> Scope: verify New detaches the token slice and token-struct metadata, not only mutable token payloads.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P48-01 | Review existing constructor snapshot tests | Completed | Existing tests cover mutable payloads and shared backing; direct token metadata mutation was not explicit |
| P48-02 | Add token-slice mutation regression | Completed | Mutate original token entries after New |
| P48-03 | Cover token kind, text, value and source positions | Completed | Parsed AST retains original integer token and source span |
| P48-04 | Cover replacement of EOF entry | Completed | Replacing caller's EOF token cannot alter parser's copied stream |
| P48-05 | Keep tests consolidated | Completed | Extend parser/parser_test.go only |
| P48-06 | Run Parser tests and generate coverprofile | Pending | Requires working Go execution runner |
| P48-07 | Archive plan and rolling records | Completed | Increment 48 recorded |

## Verification boundary

Test and plan are committed on main. Go tests and coverprofile have not run. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.

## Next increment

Continue reviewing parser AST, cursor, and snapshot invariants for uncovered behavior. CI runner allocation failures do not block development.
