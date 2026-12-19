# Increment 1072 — Parser sibling-cycle failure fixture reachability

Date: 2026-12-20
Branch: `main`

## Goal
Correct the existing Parser regression test `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure` so its second sibling actually reaches the malformed integer after the first sibling completes a two-node cycle.

## Findings
The current fixture's root references records 1 and 2. Those two records form the cycle, while records 3 and 4 (including the malformed integer) are unreachable. The test therefore expects an error from data that is never expanded.

## Tasks
- [x] Inspect `binaryObjectNodeWithResolverBudget` traversal semantics and the current fixture graph.
- [x] Archive this incremental plan.
- [ ] Rewire only the existing fixture edges: first branch 1 -> 3 -> 1; second branch 2 -> 4 (malformed integer).
- [ ] Preserve retry assertions, cycle-closure shape, and test-file grouping.
- [ ] Update development plan/status/log.
- [ ] Observe fresh CI; do not claim test success until a run executes.
