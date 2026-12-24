# Increment 3612 — File-token reserved binary-type error boundary

## Goal
Keep file-form `token` stream consumption consistent with the core Lexer when a Binary Token type is rejected immediately and has no payload.

## Finding
Lexer `scanBinary` immediately rejects Display PostScript encoded user-name token types 147/148 and unassigned type bytes 150–159. The file scanner previously retried parsing after the initial error and could consume the rest of the stream or reach EOF before reporting it.

## Changes
- Add an early error return for exactly 147, 148 and 150–159 after the first type byte has been read.
- Keep supported Binary Token types and payload-bearing validation paths unchanged.
- Add a 12-value table-driven regression in existing `vm/vm_test.go`, checking error, open file state, and untouched following sentinel byte.

## Acceptance
- Targeted: `go test ./vm -run 'TestTokenFileReservedBinaryTypesFailWithoutConsumingFollowingInput' -count=1`.
- Full suite: `go test ./... -json -timeout=300s`.
- CI results are ignored.

## Status
IMPLEMENTED / VALIDATION PENDING.
