# Parser executable-attribute AST assertions — increment 125 — 2026-12-18

Branch: main
Implementation commit: `5173231561cd808bb92a5662f0704f4916259e06`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P125-01 | Audit existing AST executable-attribute coverage | Completed | Existing tests asserted selected BOS name flags and one dictionary literal flag, but omitted ASCII atom and procedure/array flags |
| P125-02 | Assert executable flags for ASCII atom kinds | Completed | Integer, Real, executable Name, LiteralName, ImmediatelyEvaluatedName, and String flags asserted |
| P125-03 | Assert executable flags for composite syntax | Completed | Procedure is executable; bracket array and dictionary are literal |
| P125-04 | Keep assertions in existing module tests | Completed | Reuse existing tests in `parser/parser_test.go`; no new file |
| P125-05 | Execute formatting, focused tests, full suite, and coverage gate | Pending | No Go command execution output available in this turn |

## Implementation

Extended `TestParseAllAtomKinds` with an expected Executable-flag vector for all seven atom nodes. Extended `TestParseTopLevelAndComposites` to assert that a Procedure is executable while a bracket Array and Dictionary are literal.

No production implementation changes. No new test file.

## Verification boundary

gofmt, focused tests, `go test ./...`, race, fuzz, vet, and independent Lexer / Parser coverage profiles have not been executed in this turn. 100.0% statement coverage remains unmeasured and unaccepted.
