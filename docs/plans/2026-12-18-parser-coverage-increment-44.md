# Parser nested composite cursor rollback invariant — increment 44 — 2026-12-18

> Branch: main
> Scope: assert transactional cursor behavior for array/procedure-style composites and dictionaries when nested child parsing fails.
> Test organization: extend the existing parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P44-01 | Audit parseComposite and parseDictionary deferred rollback | Completed | Both restore opening-token cursor on any returned error |
| P44-02 | Assert cursor reaches end after successful array/dictionary parse | Completed | Existing success cases assert all supplied tokens consumed |
| P44-03 | Assert cursor returns to opening token after direct child failure | Completed | Existing array and dictionary error cases assert position 0 |
| P44-04 | Add nested array child failure case | Completed | Inner error rolls back outer array to position 0 |
| P44-05 | Add nested dictionary child failure case | Completed | Inner array error rolls back enclosing dictionary to position 0 |
| P44-06 | Assert depth restoration remains intact | Completed | Existing depth=2 invariant retained for every case |
| P44-07 | Keep test files consolidated | Completed | Reuse parser/parser_test.go |
| P44-08 | Run Parser tests and generate coverprofile | Pending | Requires Go execution runner |
| P44-09 | Archive plan and rolling records | Completed | Increment 44 recorded |

## Verification boundary

Changes and plan are committed on main. Tests and coverprofile have not run. No coverage percentage is claimed; Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.

## Next increment

Continue auditing state rollback on nested parse errors and remaining Parser dispatch branches. CI runner allocation failures do not block further source review and test development.
