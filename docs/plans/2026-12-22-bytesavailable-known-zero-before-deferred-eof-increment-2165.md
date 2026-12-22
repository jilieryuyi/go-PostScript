# Increment 2165 — bytesavailable known-zero deferred EOF fixture

## Finding
The regression expected `bytesavailable` to return 0 after token consumed the final whitespace while EOF remained deferred. Its fixture used `vmChunkedReader`, which deliberately exposes only `Read` and does not implement `Len()` or `Buffered()`. The File API therefore correctly returned -1 (availability unknown), not 0.

## Change
- Replace only this test's fixture with the existing `vmChunkedTerminalReader`, which forwards a known remaining-byte count through `Len()` and emits terminal EOF together with its final data.
- This makes the intended assertion precise: after token consumes the final byte, known remaining bytes are 0 while the deferred EOF has not yet been observed by a subsequent read.
- No production behavior is changed; unknown availability remains -1.
- Keep all related coverage in `vm/vm_test.go`.

## Report reconciliation
- Current main has `TestReaderLookaheadDefersEOFCloseErrorUntilNextRead`; the reported old `TestReaderLookaheadRecoversAfterEOFCloseError` is absent.
- Current `TestTokenThenReadPropagatesDeferredEOFCloseErrorAtomically` includes a closed-file retry assertion, and `readStreamByteWithEOFPolicy` rejects already-closed files. The reported nil retry result does not match the checked-in source and should be re-evaluated against the exact tested commit.

## Acceptance
- [x] Use a Len-capable reader for the known-zero availability assertion.
- [x] Preserve unknown availability as -1.
- [x] No extra test file.
- [ ] Run focused and full Go tests on synchronized main; CI ignored.

## Status
Test fixture correction committed directly to main. Runtime validation pending.
