# Increment 4930 — validate inline-image ID separators

## Baseline
The user reported `go test ./... -json -timeout=300s` passing on parent `main` revision `9ef84dd50e31da2bbd14854d2b4918eb08d31e45`. This report predates the current changes.

## Problem
An inline-image `ID` operator must be followed by PDF whitespace separating the dictionary from image data. The scanner previously returned a successful opaque skip when a top-level `ID` token was followed by EOF or a delimiter instead of whitespace.

## Changes
- Return an `ErrInvalidOptions`-wrapped error at the malformed separator position.
- Add table-driven tests for `ID` at EOF, `ID/Name`, and `ID(payload)`.
- Assert that malformed input returns no executable tokens.

## Validation
- Source and regression tests committed to remote `main`.
- User-reported full-suite pass is a parent-revision baseline only.
- Required on this exact revision: gofmt, focused inline-image tests, `go test ./... -json -timeout=300s`, and `go vet ./...`.
- **Status: IMPLEMENTED / SOURCE REVIEWED / VALIDATION PENDING.**

## Next
Review top-level malformed inline-image dictionary closers and token boundaries. Preserve fail-closed behavior while distinguishing malformed syntax from an absent inline-image start.
