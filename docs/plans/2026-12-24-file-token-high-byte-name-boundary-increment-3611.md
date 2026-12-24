# Increment 3611 — File-token high-byte name boundary

## Goal
Align file-form `token` first-byte classification with PLRM Third Edition §3.2 and the core Lexer.

## Finding
PostScript Binary Token introducers occupy 0x80–0x9F. Bytes 0xA0–0xFF are regular name bytes. The prior `isCompositeOrStringStart` predicate treated all bytes >= 0x80 as composite/binary starts, so file-form `token` failed to consume the whitespace terminator after these names.

## Changes
- Narrow `isCompositeOrStringStart` to the 0x80–0x9F introducer range.
- Extend the existing `vm/vm_test.go` with all 96 bytes 0xA0–0xFF.
- Verify the returned one-byte Name and read the underlying file to assert the terminator was consumed and the remaining bytes are exactly `tail`.

## Acceptance
- Targeted: `go test ./vm -run 'TestTokenFileHighRegularByteConsumesWhitespaceTerminator' -count=1`.
- Full suite: `go test ./... -json -timeout=300s`.
- CI results are ignored; only user-reported local test output is used for verification.

## Status
IMPLEMENTED / VALIDATION PENDING.
