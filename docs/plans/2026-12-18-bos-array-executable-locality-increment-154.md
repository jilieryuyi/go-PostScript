# BOS array executable attribute locality — increment 154 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P154-01 | Audit BOS Type 9 to AST execution-attribute mapping | Completed | Identify wrapper/reference/child locality coverage gap |
| P154-02 | Add nested BOS array fixture | Completed | BOS wrapper, root Type 9, nested Type 9 and atom records |
| P154-03 | Assert independent executable attributes | Completed | Wrapper executable; referenced arrays literal; executable name remains executable |
| P154-04 | Assert sibling and nested attribute isolation | Completed | Literal name and executable name retain their own flags |
| P154-05 | Reuse parser/parser_test.go and archive tracking docs | Completed | No new test file or production changes |
| P154-06 | Run gofmt, focused/full tests, race/vet and coverage | Pending | Record actual command outcomes only |

## Implementation

Added TestParseBOSArrayExecutableAttributesRemainLocal. The fixture models an executable BOS wrapper containing a literal referenced array. That array contains another literal referenced array and an executable name sibling; the nested array contains a literal name. Assertions cover node kinds, child counts, token kinds/values, and execution flags at every level.

This protects the AST contract that executable attributes are local to each decoded object and are not inherited across the BOS wrapper, array references, or siblings.

The test is colocated in parser/parser_test.go. No production code changes and no new test files.

## Verification

The test and tracking updates are committed on main. This environment has not executed gofmt or Go test commands; no test pass or coverage percentage is claimed. CI/runner failures do not block the next development increment.
