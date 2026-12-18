# Cyclic sibling cleanup after a later branch failure — increment 101 — 2026-12-18

> Branch: `main`
> Baseline: `898d0cbff5b16e3e46f417b15bd20a67a782f9f0`
> Target: extend existing `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P101-01 | Review existing failure cleanup and cycle sibling tests | Completed | Identify missing composition: cyclic first sibling, later failing sibling |
| P101-02 | Add a two-node cycle in the first branch and malformed atom in the second | Implemented, pending execution | First branch completes; later sibling fails |
| P101-03 | Assert shared path map is fully restored after failure | Implemented, pending execution | No transient array index remains |
| P101-04 | Repair failing atom and retry with the same path map | Implemented, pending execution | Both siblings independently expand; cycle remains finite |
| P101-05 | Reuse existing test function and file | Completed | No new test file or top-level test function |
| P101-06 | Execute focused/full tests and coverage | Pending | Requires actual Go command output |
| P101-07 | Archive plan, log, status, coverage and CI evidence | Completed | All committed on main |

## Rationale

Existing coverage proves path cleanup after a failed nested expansion and separately proves sibling cycle expansion. The missing composition is a completed cyclic first sibling followed by a later sibling failure, then a retry using the same caller-owned path map. This catches stale cycle markers that might otherwise poison retry traversal.


## Implementation record

Extended existing `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure`. The new fixture expands a two-node cycle in the first sibling, then encounters an invalid integer payload in a later sibling. It asserts the caller's path map is empty after failure, repairs the atom, retries with the same path map, and verifies that the cycle is expanded and finitely closed again while the repaired second sibling yields integer 11. No production changes, no new test file, no new top-level test function.

## Verification boundary

Committed but not execution-verified. No local Go command output, gofmt result, test result or coverage profile is available. Lexer / Parser 100.0% statement coverage is not measured or accepted.


## CI evidence — increment 101

- Go CI Run `50289268852` (#1615), Job `155115007489`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50289268794` (#1229), Job `155115006601`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Neither job exposed a Go command step or test output. Regression remains execution-unverified; runner/infrastructure failure does not block further development. No test pass is claimed.
