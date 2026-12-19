# Increment 1123 — zero-length BOS object-table views with positive capacity in cyclic snapshots

- **Branch:** `main`
- **Status:** planned; regression implementation and CI verification pending.
- **Gap:** current tests cover zero-length `[]any` views with positive capacity inside cyclic BOS graphs, and separately cover nil/allocated zero-capacity BOS tables. They do not directly cover zero-length `BinaryObjectSequenceData.Objects` views with positive capacity that overlap at different offsets and whose capacity tails contain BOS cycles.
- [ ] Add `TestNewPreservesZeroLengthOverlappingBOSTablesInsideCycles` to existing `parser/parser_test.go`; do not create a new test file.
- [ ] Build two zero-length BOS object-table views over one backing array with distinct offsets and overlapping positive capacities.
- [ ] Put cyclic BOS references in the capacity-only tail and verify all references resolve to the corresponding cloned roots.
- [ ] Verify len/cap headers, shared object-table element addresses, detached backing storage, and source mutation isolation.
- [ ] Verify both token-root orders and independent Parser instances.
- [ ] Run gofmt, focused parser tests, and full Go tests if execution is available; record only observed results.
- [ ] Recheck Go CI / Runner Diagnostic jobs and logs; distinguish runner queue issues from source failures.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- **Test organization:** keep regression in `parser/parser_test.go`.
