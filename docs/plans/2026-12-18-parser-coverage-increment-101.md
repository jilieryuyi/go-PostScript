# Cyclic sibling cleanup after a later branch failure — increment 101 — 2026-12-18

> Branch: `main`
> Baseline: `898d0cbff5b16e3e46f417b15bd20a67a782f9f0`
> Target: extend existing `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P101-01 | Review existing failure cleanup and cycle sibling tests | Completed | Identify missing composition: cyclic first sibling, later failing sibling |
| P101-02 | Add a two-node cycle in the first branch and malformed atom in the second | Planned | First branch completes; later sibling fails |
| P101-03 | Assert shared path map is fully restored after failure | Planned | No transient array index remains |
| P101-04 | Repair failing atom and retry with the same path map | Planned | Both siblings independently expand; cycle remains finite |
| P101-05 | Reuse existing test function and file | Planned | No new test file or top-level test function |
| P101-06 | Execute focused/full tests and coverage | Pending | Requires actual Go command output |
| P101-07 | Archive plan, log, status, coverage and CI evidence | Planned | All committed on main |

## Rationale

Existing coverage proves path cleanup after a failed nested expansion and separately proves sibling cycle expansion. The missing composition is a completed cyclic first sibling followed by a later sibling failure, then a retry using the same caller-owned path map. This catches stale cycle markers that might otherwise poison retry traversal.
