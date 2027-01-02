# BOS nested shared-cycle graph — increment 95 — 2026-12-18

> Branch: `main`
> Baseline: `ffaff11b8f9157c11f3a96638a25105484ad2052`
> Target: extend the existing `TestParseBinaryObjectSequenceReferenceGraphTraversal` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P95-01 | Review existing BOS graph, overlap, sibling-cycle and depth tests | Completed | Avoid duplicate single-level fixtures |
| P95-02 | Add a diamond graph whose two branches share a nested two-node cyclic subgraph | Implemented, pending execution | Both paths expand the shared nested node and close only the back-edge |
| P95-03 | Assert the two AST materializations do not alias | Implemented, pending execution | Mutating one branch's scalar leaf leaves the other unchanged |
| P95-04 | Keep regression in existing graph traversal test and file | Completed | No new test file or test function |
| P95-05 | Run gofmt and focused Parser test | Pending | Requires actual Go command output |
| P95-06 | Run full suite and independent Lexer / Parser coverage | Pending | Requires actual test output and coverprofiles |
| P95-07 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both profiles report 100.0%; otherwise document uncovered statements |
| P95-08 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Fixture design

Object 0 contains sibling arrays at records 1 and 2. Both point to record 3. Record 3 contains record 4 and an integer leaf. Record 4 points back to record 3. Each branch must independently materialize record 3, close the record-4 back-edge as a finite empty array, and preserve its own integer leaf.

No production code change is planned unless the regression demonstrates a defect.


## Implementation record

Extended the existing `TestParseBinaryObjectSequenceReferenceGraphTraversal` with a diamond-shaped object graph: two sibling branches both point to a shared nested array; that shared array contains a back-edge cycle and an integer leaf. Both branches are asserted to materialize the full shared subtree and close the back-edge as a finite empty array. Mutating one branch's integer leaf must not change the other branch's leaf. No production changes or new test files.

## Verification boundary

Test code is committed but not execution-verified. No gofmt, go test, or coverprofile output is available for this increment. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 95

- Go CI Run `50287708645` (#1609), Job `155109744936`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50287708633` (#1223), Job `155109744364`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Neither job exposed a Go command step or test output. Regression remains execution-unverified; runner/infrastructure failure does not block further development. No test pass is claimed.
