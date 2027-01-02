# Development Increment 6044 — top-level PDF stream dictionary keys

## Goal
Ensure the PDF reference helper counts only actual top-level `/Length` entries in a stream dictionary.

## Changes
- Track nested PDF dictionary and array delimiters while scanning name tokens.
- Ignore `/Length` names inside nested dictionaries and arrays.
- Preserve comment, literal-string, and hexadecimal-string skipping, as well as duplicate top-level key rejection.
- Add nested-dictionary and array regression fixtures.

## Validation
The connected GitHub editing session cannot execute Go tests. No local test pass is claimed.

Focused command:
`go test ./render -run '^(TestPDFDirectStreamLengthForReferenceTest|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1`

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
