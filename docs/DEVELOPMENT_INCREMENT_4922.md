# Increment 4922 — fail closed on malformed PDF content strings

## Baseline
The user reported that `go test ./... -json -timeout=300s` passed in full. The report is recorded against the parent revision `6e5fb13bc05e6249b41b19eabecf27c6d750ae41` (2026-12-27), which includes the duplicate-test removal and defensive test rename. It does not validate the code added in this increment.

## Findings
The PDF content-stream tokenizer `pdfContentTokensContext` previously:
- advanced by two bytes after a literal-string backslash without checking that a following byte existed;
- did not reject an unterminated literal string;
- silently ignored an unmatched literal-string closer;
- accepted arbitrary bytes and missing terminators inside hexadecimal strings.

These behaviors could let malformed lexical constructs be skipped while later resource-looking content remained available to validators.

## Changes
In `render/pdf.go`:
- Reject a dangling literal-string escape with an error wrapping `ErrInvalidOptions`.
- Consume escaped CRLF as one line-continuation sequence.
- Reject unterminated literal strings and unmatched literal-string closers.
- Validate hexadecimal strings, allowing only hexadecimal digits and PDF whitespace; reject nested openers, invalid bytes, and missing closing `>`.
- Preserve valid odd-nibble hexadecimal strings.

In `render/render_test.go`:
- Add `TestPDFContentTokensRejectMalformedStringBoundaries`.
- Cover valid CRLF continuation and odd-nibble hex strings.
- Cover dangling escape, unterminated literal string, unmatched closer, invalid hex digit, nested hex opener, and unterminated hex string.
- Assert malformed input returns an error wrapping `ErrInvalidOptions` and exposes no executable tokens.

## Validation
- Source-level review confirms the scanner changes and regression cases are present.
- Go tests have not been run in this GitHub editing environment.
- Required commands on this exact revision:
  - `gofmt -w render/pdf.go render/render_test.go`
  - `go test ./render -run 'TestPDFContentTokensRejectMalformedStringBoundaries|TestPDFContentTokensIgnoreNonExecutableText|TestPDFContentTokensIgnoreArrayOperands|TestPDFContentTokensRequireBalancedDictionaryComposites' -count=1`
  - `go test ./... -json -timeout=300s`

## Test baseline distinction
The user's full-suite pass was reported on parent HEAD `6e5fb13bc05e6249b41b19eabecf27c6d750ae41`, before this increment. It must not be represented as validation of the new scanner behavior.
