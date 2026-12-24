# Increment 3534 — BOS extended-header sequence-size byte lanes

Date: 2026-12-24

## Goal
Strengthen coverage of the 32-bit total-size field in the eight-byte BOS extended header.

## Scope
- Add `TestLexBinaryObjectSequenceExtendedHeaderSizeByteLanesExhaustive` beside the existing extended-header field-domain tests in `lexer/lexer_test.go`.
- Exercise every byte value in each of the four size-field lanes for token encodings 128–131, plus boundary/high-bit patterns.
- Verify the ordered validation outcomes: sizes 0–7 are smaller than the extended header; size 8 cannot contain the declared top-level record; sizes greater than the eight-byte input are rejected as exceeding input size.
- Assert the LexError start position and that the cursor remains immediately after the eight-byte header.
- No production change and no new test file.

## Acceptance
- Static review confirms 4 encodings × 4 lanes × 256 byte values, plus explicit boundary patterns.
- Local `go test ./... -count=1 -v -timeout 300s` validation is pending user feedback.
- CI results are ignored.

## Progress
- [x] Exhaustive byte-lane regression added to the existing lexer test file.
- [x] Committed on `main`.
- [ ] Await user local full-suite validation.
