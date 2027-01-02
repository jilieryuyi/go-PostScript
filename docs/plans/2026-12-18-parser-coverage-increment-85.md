# Nested BOS array execution attributes — increment 85 — 2026-12-18

> Branch: `main`
> Baseline: `2566ac40cbbf2001fe63ee4cd142a811c1e9e238`
> Scope: extend BOS AST execution-attribute verification through nested Type 9 array references.
> Test organization: extend existing `TestParseBinaryObjectSequencePreservesExecutableAttributes` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P85-01 | Audit BOS array attribute test depth | Completed | Existing test checked root-referenced arrays but only scalar descendants |
| P85-02 | Add nested literal Type 9 array beneath executable Type 9 array | Implemented, pending execution | Nested node remains literal |
| P85-03 | Add nested executable Type 9 array beneath literal Type 9 array | Implemented, pending execution | Nested node remains executable |
| P85-04 | Assert nested array payloads and scalar materialization | Implemented, pending execution | Both references resolve to expected integer child |
| P85-05 | Keep test in existing BOS attribute test and file | Completed | No new test function or test file |
| P85-06 | Run gofmt and focused Parser tests | Pending | Actual Go command output required |
| P85-07 | Run full tests and independent Lexer / Parser coverprofiles | Pending | Actual Go command output and coverprofiles required |
| P85-08 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both totals equal 100.0% |
| P85-09 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation record

Expanded the existing BOS execution-attribute test's object table with two nested Type 9 array references that point to the same integer object:
- an executable outer array contains a literal nested array;
- a literal outer array contains an executable nested array.

Assertions verify the nested array kinds and execution flags, and confirm each nested reference materializes the expected integer child. This checks that execution attributes belong to each BOS array record and are not inherited from parent nodes.

No production code changes. No new test function or test file.

## Verification boundary

The test change is implemented but not execution-verified until a Go runner provides actual command output. Parser / Lexer coverprofiles have not been generated for this increment; 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 85

- Go CI Run `50284294811` (#1599), Job `155098165810`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50284295096` (#1213), Job `155098166002`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go command output or coverage artifact was exposed. Test implementation is not execution-verified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
