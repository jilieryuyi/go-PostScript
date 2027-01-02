# Increment 3614 — Exhaustive Binary Token frame-length boundaries

## Goal
Verify that the file-form `token` frame-completeness classifier agrees with the Lexer for every representation selector and the supported string length encodings.

## Scope
- Fixed-width Binary Token frames (types 132–141, plus encoded system names 145/146).
- One-byte length strings (142), big-endian word length strings (143), and little-endian word length strings (144).
- Fixed-point representation selector (137).
- Homogeneous number array representation selector and count (149).

## Changes
- Reformat `isCompleteFileBinaryTokenFrame` into explicit, reviewable branches.
- Add tests for every representation byte 0x00–0xFF for types 137 and 149, checking the exact final payload boundary.
- Add all 256 one-byte string lengths and verify one byte before and at the frame end.
- Verify 16-bit string lengths using a 258-byte payload for both byte orders.
- Add fixed-width frame checks at the incomplete and complete boundaries.
- Keep tests in existing `vm/vm_test.go`; no new test file.

## Acceptance
- Targeted: `go test ./vm -run 'TestCompleteFileBinaryTokenFrameLengthBoundaries' -count=1`.
- Full suite: `go test ./... -json -timeout=300s`.
- CI results are ignored.

## Status
IMPLEMENTED / VALIDATION PENDING.
