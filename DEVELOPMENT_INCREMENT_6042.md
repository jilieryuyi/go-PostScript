# Development Increment 6042 — enforce exact PDF reference stream boundaries

## Goal
Make the test-only PDF reference parser reject malformed stream lengths and trailing data instead of accepting a decoded prefix as valid page content.

## Changes
- Require the declared stream bytes to be followed by a PDF end-of-line marker and the endstream keyword.
- Accept LF, CRLF, and CR line endings and legal trailing PDF whitespace.
- Reject missing EOL markers, missing or malformed endstream markers, truncated/overlong declared lengths, and non-whitespace trailing bytes.
- Add focused table-driven boundary tests and apply the validation before plain or FlateDecode stream handling.

## Validation
Local Go execution is not available through the connected GitHub editing session. No test pass is claimed.

Focused command:
`go test ./render -run '^(TestPDFStreamEndMarkerForReferenceTest|TestPDFDirectStreamLengthForReferenceTest|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1`

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
