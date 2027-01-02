# Development Increment 6048 — PDF lookup stream boundary coverage

## Changes
Added TestPDFColorSpaceLookupStreamBoundaries to render/pdf_devicen_test.go. It calls the production decodePDFColorSpaceLookupStreamContext function directly and verifies exact payload preservation for LF, CRLF, and CR separators. Missing EOL and bytes between the declared payload and endstream must return ErrInvalidOptions.

Also corrected the Increment 6047 generated-PDF fixture strings: Go source now uses actual escaped newline/carriage-return sequences, rather than literal backslash characters in the PDF fixture.

## Validation
The root debug.log still reports an old Increment 6005 run, so it is not evidence for these changes. Tests were not executable through the GitHub editing connection.

Focused command:
`go test ./render -run '^(TestPDFResourceValidatorStreamLengthBoundaries|TestPDFColorSpaceLookupStreamBoundaries)$' -count=1`

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
