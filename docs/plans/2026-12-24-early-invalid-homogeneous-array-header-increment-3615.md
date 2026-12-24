# Increment 3615 — Early rejection of invalid homogeneous-array headers

## Goal

Make file-form `token` stop at the earliest definitive invalid Binary Token header boundary and ensure invalid regression fixtures are independently rejected by the shared Lexer/parser path.

## Findings

- Type 149 homogeneous-number-array tokens begin with a representation byte followed by a two-byte element count.
- `lexer.scanBinary` rejects unsupported representation bytes; count and payload bytes cannot make such a representation valid.
- The prior file-frame classifier waited for all three header bytes before classifying an invalid representation as a complete invalid frame.
- The user-reported repeated failure warrants a direct assertion that each invalid fixture is rejected by `parseOneTokenSource`, independently of file-stream handling.

## Changes

- Updated `isCompleteFileBinaryTokenFrame` to return definitive-invalid for unsupported type-149 representation bytes as soon as the representation byte is present.
- Strengthened `TestTokenFileInvalidBinaryPayloadStopsAtFrameBoundary` with a direct `parseOneTokenSource` rejection assertion for each invalid fixture.
- Added representative early-header checks for unsupported representations 50, 127, 178 and 255 in the existing `vm/vm_test.go`.
- No new test file; no CI results used.

## Validation

- Implementation committed to `main`.
- Awaiting user-reported `go test ./... -json -timeout=300s` result.
