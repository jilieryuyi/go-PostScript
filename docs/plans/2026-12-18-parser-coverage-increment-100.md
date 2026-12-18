# Mixed empty and mutual-cycle BOS references — increment 100 — 2026-12-18

> Branch: `main`
> Baseline: `c62065d1ce51d4d3a8e914dc7b946ae4fc2c4fcb`
> Target: extend existing `TestParseBinaryObjectSequenceReferenceGraphTraversal`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P100-01 | Review prior mixed self-cycle and mutual-cycle tests | Completed | New case composes distinct branches without duplicating existing standalone cases |
| P100-02 | Add an end-boundary empty sibling beside a two-node mutual cycle | Implemented, pending execution | Empty sibling and mutual cycle have expected finite AST shape |
| P100-03 | Verify exact max-depth boundary for cycle closure | Implemented, pending execution | Depth below closure rejects; exact closure depth accepts |
| P100-04 | Reuse existing graph traversal test and file | Completed | No new test file or top-level test function |
| P100-05 | Execute focused/full tests and generate coverage profiles | Pending | Requires actual Go command output |
| P100-06 | Archive plan, log, status, coverage and CI evidence | Completed | All records committed on main |

## Rationale

Increment 99 combines an empty boundary reference with a self-cycle. This increment raises the graph complexity to a two-node mutual cycle beside the empty sibling. It checks that the empty branch does not contaminate cycle-path state and that the closing edge still consumes the correct depth budget.


## Implementation record

Extended existing `TestParseBinaryObjectSequenceReferenceGraphTraversal` with a root array containing an object-table-end zero-length reference beside a two-node mutual cycle. The mutual cycle closes at depth 4: max depth 3 must reject, while max depth 4 must accept. Assertions verify the empty sibling and both cycle traversal shapes close as finite leaf nodes. No production changes, no new test file, no new top-level test function.

## Verification boundary

Committed but not execution-verified. No local Go command output, gofmt result, test result or coverage profile is available. Lexer / Parser 100.0% statement coverage is not measured or accepted.


## CI evidence — increment 100

- Runner Diagnostic Run `50288962512` (#1228), Job `155113971978`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Go CI Run `50288962617` (#1614), Job `155113972337`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Neither job exposed a Go command step or test output. Regression remains execution-unverified; runner/infrastructure failure does not block further development. No test pass is claimed.
