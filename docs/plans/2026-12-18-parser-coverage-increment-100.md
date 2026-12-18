# Mixed empty and mutual-cycle BOS references — increment 100 — 2026-12-18

> Branch: `main`
> Baseline: `c62065d1ce51d4d3a8e914dc7b946ae4fc2c4fcb`
> Target: extend existing `TestParseBinaryObjectSequenceReferenceGraphTraversal`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P100-01 | Review prior mixed self-cycle and mutual-cycle tests | Completed | New case composes distinct branches without duplicating existing standalone cases |
| P100-02 | Add an end-boundary empty sibling beside a two-node mutual cycle | Planned | Empty sibling and mutual cycle have expected finite AST shape |
| P100-03 | Verify exact max-depth boundary for cycle closure | Planned | Depth below closure rejects; exact closure depth accepts |
| P100-04 | Reuse existing graph traversal test and file | Planned | No new test file or top-level test function |
| P100-05 | Execute focused/full tests and generate coverage profiles | Pending | Requires actual Go command output |
| P100-06 | Archive plan, log, status, coverage and CI evidence | Planned | All records committed on main |

## Rationale

Increment 99 combines an empty boundary reference with a self-cycle. This increment raises the graph complexity to a two-node mutual cycle beside the empty sibling. It checks that the empty branch does not contaminate cycle-path state and that the closing edge still consumes the correct depth budget.
