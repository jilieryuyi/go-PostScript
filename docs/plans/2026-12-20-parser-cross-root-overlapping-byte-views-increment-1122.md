# Increment 1122 — cross-root overlapping byte views across token and BOS payload paths

- **Branch:** `main`
- **Status:** regression committed; CI and executable test verification pending.
- **Gap:** prior regressions covered overlapping byte views rooted in separate ordinary tokens and nested views in a BOS/any graph; mixed graph coverage did not directly combine partial overlap across a direct token root and a BOS object-table root.
- [x] Add `TestNewPreservesOverlappingByteViewsAcrossTokenAndBOSRoots` to existing `parser/parser_test.go`; no new test file.
- [x] Use one caller-owned byte backing with different offsets, lengths, and capacities: one view as a direct token payload and another as a BOS object value.
- [x] Verify exact len/cap and shared cloned byte address across the two traversal roots.
- [x] Verify full-capacity contents and detached storage after caller backing mutation.
- [x] Mutate the overlap through the BOS snapshot and verify visibility through the direct token snapshot without changing caller storage.
- [ ] Run gofmt, focused parser tests, and full Go tests; execution evidence is not available yet, so no pass is claimed.
- [ ] Recheck Go CI / Runner Diagnostic jobs and logs; classify queue/runner infrastructure separately from source failures.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- **Test commit:** `fb569125b3659d829d4f33f70ac83eb2b131c990`.
- **Test organization:** retained in `parser/parser_test.go`.
