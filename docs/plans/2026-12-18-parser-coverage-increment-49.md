# Parser precondition state invariants — increment 49 — 2026-12-18

> Branch: main
> Scope: verify defensive precondition failures in parseComposite and parseDictionary do not mutate parser traversal state.
> Test organization: extend parser/parser_test.go only.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P49-01 | Audit composite and dictionary precondition branches | Completed | Existing tests exercised all error categories but only depth-limit state |
| P49-02 | Assert cursor remains unchanged for every non-nil parser precondition failure | Completed | Both precondition test tables check pos == 0 |
| P49-03 | Assert nesting depth remains unchanged for every non-nil parser precondition failure | Completed | Capture initial depth and compare after each failure |
| P49-04 | Preserve consolidated test layout | Completed | Existing parser/parser_test.go extended; no new files |
| P49-05 | Run parser tests and collect coverage | Pending | Requires working Go test runner |
| P49-06 | Archive plan and rolling records | Completed | Increment 49 recorded |

## Verification boundary

The regression assertions and documentation are committed to main. Tests and coverage have not been executed in this environment. No coverage percentage is claimed.

## Next increment

Continue with remaining parser traversal and AST invariants; runner allocation issues must not block code and plan progress.
