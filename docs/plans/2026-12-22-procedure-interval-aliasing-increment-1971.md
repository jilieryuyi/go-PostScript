# Increment 1971 — Procedure interval aliasing and mutation semantics

## Scope
Verify that procedure-backed getinterval views preserve true shared-storage semantics across reads and writes, that later access restrictions apply to pre-existing views, and that overlapping writes consume stable source snapshots.

## Findings and coverage
- Procedure getinterval returns an Array view over the original procedure child slice.
- Array views share access state with the procedure Identity.
- Runtime array reads produce detached snapshots; putinterval and copy write from those snapshots, making overlapping source/destination regions deterministic.
- Added operator-level regressions (not only object helper tests) for procedure view mutation, post-creation readonly restriction, unchanged operands/state on rejected writes, and overlapping procedure putinterval.

## Progress
- [x] Verify procedure getinterval view writes through to the original procedure.
- [x] Verify access restrictions applied after view creation reject writes through that view.
- [x] Verify failed view mutation preserves operands and original procedure contents.
- [x] Verify overlapping procedure interval source uses a stable snapshot.
- [ ] Extend coverage to procedure-backed copy destination and overlapping array view copy.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.
- [ ] Review and document concurrency expectations for shared access state.
