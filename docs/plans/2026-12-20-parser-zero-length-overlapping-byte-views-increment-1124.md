# Increment 1124 — zero-length overlapping byte payload views across Token and BOS roots

- **Branch:** `main`
- **Status:** regression planned; implementation and CI verification pending.
- **Gap:** byte-slice snapshot coverage currently checks non-empty overlapping views across direct Token and BOS roots. It does not directly check zero-length views with positive capacity, where all meaningful data is reachable only by reslicing the capacity tail.
- [ ] Add `TestNewPreservesZeroLengthOverlappingByteViewsAcrossTokenAndBOSRoots` to existing `parser/parser_test.go`; do not create a new test file.
- [ ] Use two zero-length byte views at different offsets into one caller-owned backing array, one as a direct token payload and one inside a BOS object table.
- [ ] Verify len/cap headers, overlap address identity after reslicing to capacity, and detached storage.
- [ ] Verify caller mutations do not leak into the snapshot and snapshot writes remain visible through the overlapping view without modifying caller storage.
- [ ] Run gofmt, focused parser tests, and the full Go test suite when an executable environment is available; do not mark unexecuted tests as passed.
- [ ] Inspect Go CI and Runner Diagnostic jobs/logs; classify queue/runner failures separately from source failures.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- **Test organization:** retain the regression in `parser/parser_test.go`.
undefined