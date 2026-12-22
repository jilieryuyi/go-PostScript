# Increment 2160 — Preserve data-plus-error reader bytes during tokenization

## Problem
`TestTokenThenBytesAvailablePreservesDeferredEOFForRead` uses `vmDataAndErrorReader` with input `123 ` and `io.EOF`. The helper previously copied at most len(p) bytes, marked itself done, and returned EOF immediately. Since `readStreamByte` deliberately reads one byte at a time, this fake reader discarded the remaining bytes and reported EOF after the first byte, violating the io.Reader contract.

## Change
- Corrected the shared test reader to track an offset and return a terminal error only with the final data chunk (or on the following read when data is empty).
- Existing token regression now exercises the intended sequence: token consumes the full token and whitespace terminator without observing EOF; bytesavailable preserves the deferred EOF; read observes EOF and propagates the underlying Close error exactly once.
- Kept the change in the existing `vm/vm_test.go`; no new test file and no production behavior change.

## Related stale failure
The reported `TestReadLineThenStringReadersAtEOFCloseOnce` name no longer exists on current main. It was renamed to `TestReadLineThenStringReadersAtEOFRespectCloseOwnership` in Increment 2159, with LF + readstring/readhexstring correctly asserting open / zero Close calls. The reported closed / 1 expectation indicates a test checkout that has not synchronized with current main; do not restore that contradictory expectation.

## Acceptance
- [x] Make the test reader honor partial reads and preserve unconsumed bytes.
- [x] Keep data-plus-EOF deferred until all bytes have been delivered.
- [x] Preserve token / bytesavailable / read EOF-close-error behavior.
- [x] Keep tests grouped in `vm/vm_test.go`.
- [ ] Run focused and full Go tests on a synchronized checkout; CI ignored.

## Status
Test helper corrected and committed directly to main. Runtime validation pending.
