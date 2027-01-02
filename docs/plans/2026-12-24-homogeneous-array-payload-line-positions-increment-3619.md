# Increment 3619 — Homogeneous-array opaque payload line positions

## Goal
Verify that binary numeric payload bytes preserve exact source line/column accounting, including CRLF sequences that cross the payload boundary.

## Changes
- Added TestLexHomogeneousNumberArrayPayloadLineEndings to existing lexer/lexer_test.go.
- Case 1 places CRLF inside a four-byte homogeneous-array element and verifies the following name token starts on line 2, column 3.
- Case 2 ends the opaque payload with CR and places LF immediately after the payload; verifies pending-CR handling treats the pair as one line ending and starts the following name at line 2, column 1.
- Reuses the existing lexer test file; no production code or new test file.

## Validation
- Increment 3618: user reports `go test ./... -json -timeout=300s` passed completely; mark VERIFIED / 100%.
- Increment 3619: local focused/full Go test validation pending user feedback.
- Hosted CI results are intentionally ignored.

## Progress
IMPLEMENTED / 90% — regression test committed to main; validation pending.
