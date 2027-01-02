# BOS top-level recursion path isolation — increment 94 — 2026-12-18

> Branch: `main`
> Baseline: `5490c84f1b9c96b7f7a314189903dbf147522c3e`
> Target: extend existing `TestParseBinaryObjectSequenceHandlesMutualAndSharedArrayReferences` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P94-01 | Inspect Parser BOS top-level loop and shared path map lifecycle | Completed | One path map is reused across top-level records; recursive calls defer path cleanup |
| P94-02 | Add a top-level self-cycle followed by a second top-level reference to the same record | Implemented, pending execution | Both top-level records refer to object-table index 0 |
| P94-03 | Assert second top-level reference expands the previously visited target, rather than treating it as an immediate cycle | Implemented, pending execution | Second root contains a nested cycle-closing child |
| P94-04 | Keep regression in existing Parser test function/file | Completed | No new test function or file |
| P94-05 | Run gofmt and focused Parser test | Pending | Requires actual Go command output |
| P94-06 | Run full suite and independent Lexer / Parser coverage | Pending | Requires actual test output and coverprofiles |
| P94-07 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both profiles report 100.0%; otherwise list uncovered statements |
| P94-08 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation rationale

The Parser creates one recursion-path map per BOS token and reuses it for the sequence's top-level records. The recursive helper must remove every index it adds, including when a cycle closes. A regression with a self-referential first top-level record followed by a second top-level record that references the first record checks that top-level siblings do not inherit stale path state.

No production code change is planned unless the regression demonstrates a defect.


## Implementation record

Extended `TestParseBinaryObjectSequenceHandlesMutualAndSharedArrayReferences` with two top-level array records that both reference object-table index 0, where index 0 is self-cyclic. The first top-level expansion must close its own cycle; the second must expand index 0 again and only close the cycle on its nested recursive visit. The regression stays in the existing test function and file; no production changes or new test files.

## Verification boundary

Test code is committed but not execution-verified. No gofmt, go test, or coverprofile output is available for this increment. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 94

- Go CI Run `50287455673` (#1608), Job `155108873706`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50287455630` (#1222), Job `155108872872`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Neither job exposed a Go command step or test output. Regression remains execution-unverified; runner/infrastructure failure does not block further development. No test pass is claimed.
