# Increment 4924 — fail closed on malformed nested PDF composites

## Baseline
The user reported `go test ./... -json -timeout=300s` passing on parent `main` revision `046c1f5b5c0d0e65b5a8876f95d3df4aae14c344`. This report predates the current source and test changes and is not presented as validation of this increment.

## Problem
The shared `skipPDFContentCompositeContext` scanner already tracked nested arrays and dictionaries in order, but it treated malformed strings inside composites more permissively than the top-level content tokenizer. A trailing escape could advance beyond the input, unterminated literal and hexadecimal strings were not reported, invalid hex bytes were skipped, and malformed nesting could consume the remainder without an error.

## Changes
- Make dangling literal-string escapes and unterminated nested literal strings return errors wrapping `ErrInvalidOptions`.
- Validate hexadecimal string characters and reject nested openers and missing terminators.
- Reject mismatched array/dictionary closers and unclosed composite operands.
- Preserve the legacy integer-only skip helper contract by consuming the remaining input on malformed operands; context-aware tokenization still receives the detailed error.
- Retain periodic context-cancellation checks during large scans.
- Extend the existing PDF tokenizer test section in `render/render_test.go` with malformed nested dictionary/array strings and delimiter cases. Tests assert that malformed content yields no executable tokens.

## Validation
- Source and regression test changes are committed on remote `main`.
- The user's full-suite pass is recorded only for the parent revision.
- Required on this exact revision: `gofmt -w render/pdf.go render/render_test.go`, focused PDF tokenizer/composite tests, `go test ./... -json -timeout=300s`, and `go vet ./...`.
- **Status: IMPLEMENTED / SOURCE REVIEWED / VALIDATION PENDING.** No execution result is claimed for the new code.

## Next
Review inline-image dictionary scanning for the same nested literal/hex string boundary weaknesses, then validate resource-reference extraction against malformed and valid inline-image operands.
