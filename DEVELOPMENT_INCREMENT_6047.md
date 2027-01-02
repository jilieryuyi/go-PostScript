# Development Increment 6047 — production PDF stream boundary regression

## Changes
Added TestPDFResourceValidatorStreamLengthBoundaries in render/pdf_devicen_test.go. The test constructs minimal PDF object graphs and validates the production resource-object validator against LF, CRLF, and CR stream terminators. It also checks rejection of a missing EOL and unexpected bytes between the declared payload and endstream.

No production conversion behavior changed; this increment locks down the existing stream-length boundary contract at the production validator boundary.

## Validation
The repository root debug.log still contains an Increment 6005 run and is stale. Go tests could not be executed from the connected GitHub editing session.

Focused command:
`go test ./render -run '^TestPDFResourceValidatorStreamLengthBoundaries$' -count=1`

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
