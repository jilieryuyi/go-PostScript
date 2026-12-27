# Increment 4923 — reject stray PDF content-stream delimiters

## Baseline
The user reported that `go test ./... -json -timeout=300s` passed on the pre-change main revision `3e6a88317b27affae53f0bd2c493ea6f6ea03214`. This report is recorded as the parent baseline only; it does not validate this increment.

## Findings
`pdfContentTokensContext` previously skipped unmatched array closers and procedure braces. It also consumed either a single `>` or `>>` without requiring a matching dictionary opener. Since arrays and dictionaries are consumed as complete opaque operands, these delimiters outside a composite are malformed.

## Changes
In `render/pdf.go`:
- Reject unmatched `]` with an error wrapping `ErrInvalidOptions`.
- Reject `{` and `}` because PostScript procedure delimiters are not valid PDF content-stream delimiters.
- Reject unmatched `>` and `>>` rather than silently advancing.

In `render/render_test.go`:
- Extend `TestPDFContentTokensRejectMalformedStringBoundaries`.
- Cover unmatched array close, unmatched dictionary close, single dictionary close, and unexpected procedure opening/closing delimiters.
- Reuse the existing regression table rather than creating another test file.

## Validation
- Source changes and test additions were reviewed through GitHub.
- The container has Go 1.23.2, but cloning the repository failed because DNS resolution for github.com is unavailable.
- The GitHub editing connection cannot execute Go commands.
- Required validation on this exact revision:
  - `gofmt -w render/pdf.go render/render_test.go`
  - `go test ./render -run 'TestPDFContentTokensRejectMalformedStringBoundaries|TestPDFContentTokensIgnoreNonExecutableText|TestPDFContentTokensIgnoreArrayOperands|TestPDFContentTokensRequireBalancedDictionaryComposites' -count=1`
  - `go test ./... -json -timeout=300s`
  - `go vet ./...`

## Status
**IMPLEMENTED / SOURCE REVIEWED / VALIDATION PENDING.** The parent-revision test report must not be represented as validation of these new changes.
