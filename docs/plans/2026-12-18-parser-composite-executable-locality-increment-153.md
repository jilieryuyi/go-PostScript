# Parser composite executable attribute locality — increment 153 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P153-01 | Audit existing AST kind and executable tests | Completed | Identify missing parent/child execution-attribute locality assertions |
| P153-02 | Add mixed nested composite AST fixture | Completed | Procedure, Array, Dictionary and atom operands are nested |
| P153-03 | Assert composite executable semantics | Completed | Procedure executable; bracket Array and Dictionary literal |
| P153-04 | Assert child attributes do not inherit parent state | Completed | Name/LiteralName and nested composite flags match their own semantics |
| P153-05 | Reuse parser/parser_test.go and archive tracking docs | Completed | No new test file or production changes |
| P153-06 | Run gofmt, focused/full tests, race/vet and coverage | Pending | Record actual command outcomes only |

## Implementation

Added TestParseCompositeExecutableAttributesAreLocal. The fixture checks a Procedure containing literal and executable names, a literal Array with a nested executable Procedure, and a literal Dictionary; additional top-level Array and Dictionary cases verify the same locality rule.

This is an AST contract regression: a composite node's Executable flag describes that object only and is not inherited by its children. The test is colocated in parser/parser_test.go.

## Verification

The test and tracking updates are committed on main. This environment has not executed gofmt or Go test commands; no test pass or coverage percentage is claimed. CI/runner failures do not block continued development.
