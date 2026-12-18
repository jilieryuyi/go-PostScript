# Overlapping BOS nested-reference independence — increment 91 — 2026-12-18

> Branch: `main`
> Baseline: `5b2d04f53e884ed6c40a4b64b7455c62a2e0d583`
> Test target: strengthen `TestParseBinaryObjectSequenceOverlappingArrayRanges` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P91-01 | Audit top-level count and overlapping reference coverage | Completed | Count bounds, tail records and overlapping scalar ranges already covered |
| P91-02 | Make overlapping ranges include a shared nested Type 9 record | Implemented, pending execution | Three traversal paths materialize the same nested record |
| P91-03 | Assert nested subtree shape and leaf values for both roots | Implemented, pending execution | Each expansion contains nested array -> integer 11 |
| P91-04 | Assert materialized AST subtrees do not alias | Implemented, pending execution | Mutating one copy leaves two other copies unchanged |
| P91-05 | Keep coverage in existing parser test function | Completed | No new test function or file |
| P91-06 | Run gofmt and focused Parser tests | Pending | Requires actual Go command output |
| P91-07 | Run full suite and independent Lexer / Parser coverage | Pending | Requires actual test output and coverprofiles |
| P91-08 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both profiles report 100.0% |
| P91-09 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation record

Strengthened the existing overlapping-range binary fixture. The two top-level array references overlap on a Type 9 nested-array record, which itself references integer 11. The nested record is materialized through three paths: as a descendant of the first range, as the second member of that first range, and as the first member of the second range.

Assertions verify all three expanded subtrees and mutate one leaf to prove the other two materializations remain independent. No production code changes. No new test function or test file.

## Verification boundary

Implementation is committed but not execution-verified until Go command output is available. Lexer / Parser coverprofiles have not been generated for this increment; 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 91

- Go CI Run `50286450124` (#1605), Job `155105505945`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50286450116` (#1219), Job `155105504853`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go command output or coverage artifact was exposed. Test implementation is not execution-verified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
