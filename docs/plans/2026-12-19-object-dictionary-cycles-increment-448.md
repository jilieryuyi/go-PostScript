# Increment 448 — Dictionary self-reference and cyclic graph semantics

## Goal
Specify the shallow CopyFrom contract for cyclic object graphs. CopyFrom must copy top-level entries without recursively traversing or cloning nested Dictionary pointers; self and mutual references remain pointers to the original graph.

## Scope
- Add one grouped regression test in object/object_test.go beside existing CopyFrom graph tests.
- Create a source Dictionary with a direct self-reference.
- Create a peer Dictionary that points back to the source, forming a mutual cycle.
- Copy the source into a distinct destination and verify the destination's self-reference payload still points to source, not destination.
- Verify the peer reference and its back-edge retain identity and can be traversed/mutated without recursive copying.
- Verify top-level destination membership remains independent from source membership.
- No production changes unless a concrete defect is demonstrated; no new test files.

## Checklist
- [x] Inspect CopyFrom implementation: candidate entries are built from shallow Object values, with no graph traversal.
- [x] Inspect existing nested-reference test to avoid duplicating direct/Array/Procedure alias coverage.
- [x] Archive this incremental plan.
- [x] Add self-reference and mutual-cycle regression coverage.
- [ ] Run gofmt, focused object tests, and go test ./...; record actual outcomes.
- [ ] Inspect push Go CI and Runner Diagnostic; CI failure does not block development.
- [ ] Update DEVELOPMENT_STATUS.md and DEVELOPMENT_LOG.md.

## Test organization
Append one focused test to object/object_test.go. Keep related Dictionary CopyFrom graph tests together.

## Validation policy
Never report tests passed unless actually executed. Separate local validation from GitHub Actions outcomes.


## Implementation record
- Added `TestDictionaryCopyFromPreservesSelfAndMutualCycles` to `object/object_test.go`.
- Covers a direct source self-reference, a source-to-peer edge and peer-to-source back-edge, pointer identity after CopyFrom, shared mutation through the preserved peer reference, and independent top-level destination membership.
- Test commit: `ea906330f2dee9cc7747dbc8aa94355088884b68`.
- No production code changes and no new test files.
- Local gofmt and Go tests have not been executed; validation remains unverified.

- [x] Push CI 已检查：Runner Diagnostic Run `50399294785` 与 Go CI Run `50399295102` 均 completed/failure；Job `155497260198`、`155497262465` 的 `steps=null` 且 `logs_url=null`，无法确认失败原因。CI 失败不阻塞开发；本地测试未执行。
