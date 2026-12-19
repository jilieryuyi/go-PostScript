# Increment 1122 — cross-root overlapping byte views across token and BOS payload paths

- **Branch:** `main`
- **Status:** planned; implementation and CI verification pending.
- **Gap:** current regressions cover overlapping byte views rooted in separate ordinary tokens and overlapping views nested in a BOS/any graph, while mixed graph coverage checks shared byte payload identity with matching views. Add the missing combined case: partially overlapping byte views discovered through a direct token root and a BOS object-table root.
- [ ] Add `TestNewPreservesOverlappingByteViewsAcrossTokenAndBOSRoots` to existing `parser/parser_test.go`; do not create a new test file.
- [ ] Use one caller-owned byte backing with different offsets, lengths, and capacities: one view as a direct token payload and another as a BOS object value.
- [ ] Verify exact len/cap and shared cloned byte address across the two traversal roots.
- [ ] Verify full-capacity contents and detached storage after caller backing mutation.
- [ ] Mutate the overlap through the BOS snapshot and verify visibility through the direct token snapshot without changing caller storage.
- [ ] Run gofmt, focused parser tests, and full Go tests if execution is available; record only observed results.
- [ ] Recheck Go CI / Runner Diagnostic jobs and logs; classify queue/runner infrastructure separately from source failures.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- **Test organization:** keep the regression in `parser/parser_test.go`.
