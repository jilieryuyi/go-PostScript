# Increment 4925 — validate inline-image dictionary strings

## Baseline
The user reported `go test ./... -json -timeout=300s` passing on parent `main` revision `60895173fa3cf731c6d717abb890e9ce13bd07bc`. This is a pre-change baseline, not validation of this increment.

## Problem
Inline-image dictionaries use a dedicated scanner because their entries are not enclosed in a normal PDF dictionary object. Its literal-string branch advanced two bytes after every backslash without checking bounds or verifying that the string closed. Its hexadecimal-string branch skipped arbitrary bytes and accepted missing terminators.

## Changes
- Reject dangling literal-string escapes and unterminated nested literal strings.
- Consume escaped CRLF line continuations correctly.
- Validate hexadecimal digits and PDF whitespace; reject nested '<' openers and unterminated hex strings.
- Retain periodic context-cancellation checks.
- Add five context-aware tokenizer regression cases in the existing render test file. Each malformed inline-image dictionary must wrap `ErrInvalidOptions` and expose no executable tokens.

## Validation
- Source and tests are committed on remote `main`.
- The user's full-suite pass is recorded only for the parent revision.
- Required on this exact revision: gofmt, focused inline-image tests, `go test ./... -json -timeout=300s`, and `go vet ./...`.
- **Status: IMPLEMENTED / SOURCE REVIEWED / VALIDATION PENDING.**

## Next
Review inline-image `EI` terminator detection. Since the payload is binary, verify boundary handling, false-positive candidates, and malformed/truncated streams against the parser's fail-closed behavior.
