# Mixed empty and cyclic BOS references — increment 99 — 2026-12-18

> Branch: `main`
> Baseline: `f1a475f45dd8da2e42a7aacaaf246f2d00420d22`
> Target: extend existing `TestParseBinaryObjectSequenceReferenceGraphTraversal`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P99-01 | Review existing cycle/depth and empty-boundary tests | Completed | Avoid duplicating increments 95–98 |
| P99-02 | Add a graph mixing a zero-length boundary array and a self-cycle sibling | Implemented, pending execution | Both branches materialize with expected finite shape |
| P99-03 | Check max-depth boundary on the mixed graph | Implemented, pending execution | Limit below cycle-closing depth rejects; exact boundary accepts |
| P99-04 | Reuse existing test function and file | Completed | No new test file or top-level test function |
| P99-05 | Execute focused/full Go tests and coverage | Pending | Requires actual Go command output |
| P99-06 | Archive plan, log, status, coverage and CI evidence | Completed | All committed on main |

## Rationale

Earlier increments separately cover empty end-boundary references, self/multi-node cycles, and depth limits. This increment composes a legal empty-array sibling with a self-referential sibling in one object graph. It verifies that empty materialization does not disturb traversal state and that a cycle-closing array still consumes depth budget.


## Implementation record

Extended existing `TestParseBinaryObjectSequenceReferenceGraphTraversal` with a graph whose root contains (1) a zero-length array reference at the object-table end and (2) a self-referential array. The test requires max depth 2 to reject the cycle-closing array at depth 3, and max depth 3 to accept it as a finite leaf. It also checks that the empty sibling remains empty. No production code changes, no new test file, no new top-level test function.

## Verification boundary

Committed but not execution-verified. No local Go command output, gofmt result, test result or coverage profile is available. 100.0% Lexer / Parser statement coverage is not measured or accepted.


## CI evidence — increment 99

- Go CI Run `50288729874` (#1613), Job `155113179581`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50288729811` (#1227), Job `155113179466`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Neither job exposed a Go command step or test output. Regression remains execution-unverified; runner/infrastructure failure does not block further development. No test pass is claimed.
