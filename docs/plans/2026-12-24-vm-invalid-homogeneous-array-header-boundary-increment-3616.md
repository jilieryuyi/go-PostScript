# Increment 3616 — Invalid homogeneous-array header boundary regression

## Goal
Align the file-form `token` regression with the earliest definitive-invalid boundary for Binary Token type 149, without consuming bytes that belong to the unread stream after the invalid representation.

## Findings
- Type 149's representation byte is sufficient to reject an unsupported representation; the following count and payload bytes cannot make it valid.
- `isCompleteFileBinaryTokenFrame` intentionally classifies an unsupported representation after the two-byte prefix `149, representation`.
- The Increment 3615 test incorrectly expected the scanner to consume the two count bytes and then expose the following sentinel. That contradicted the early-rejection behavior being tested.
- The Lexer/parser assertion still needs the complete fixture so it independently proves the invalid representation is rejected by the shared parser path.

## Changes
- Kept the complete four-byte invalid type-149 fixture for the direct `parseOneTokenSource` rejection assertion.
- Updated `TestTokenFileInvalidBinaryPayloadStopsAtFrameBoundary` to assert exact unread suffix bytes per case.
- For invalid type-149 representation 50, assert the two count bytes remain unread before the sentinel; boolean and fixed-point invalid cases retain their existing one-byte sentinel expectation.
- Reused `vm/vm_test.go`; no new test file and no production-code change.

## Acceptance / status
- [x] Distinguish complete Lexer fixture from the file scanner's earliest definitive-invalid prefix.
- [x] Assert exact remaining stream bytes after the error.
- [x] Keep tests grouped in the existing VM test file.
- [ ] Local focused and full Go test validation (awaiting user-run result).
- [x] Ignore hosted CI results.

## Progress
IMPLEMENTED / 90% — code and regression assertions committed to `main`; local test validation pending.
