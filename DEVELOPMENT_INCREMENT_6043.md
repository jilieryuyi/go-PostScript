# Development Increment 6043 — parse PDF /Length name tokens safely

## Goal
Avoid false PDF stream dictionary errors when comments or string values contain text resembling `/Length`.

## Changes
- Scan PDF name tokens instead of searching raw dictionary bytes for `/Length`.
- Skip comments, nested literal strings (including escaped characters), and hexadecimal strings.
- Keep duplicate actual `/Length` rejection and direct non-negative integer validation.
- Add focused cases for commented-out keys and string/hex payloads containing `/Length` text.

## Validation
Local Go execution is not available through the connected GitHub editing session. No test pass is claimed.

Focused command:
`go test ./render -run '^(TestPDFDirectStreamLengthForReferenceTest|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1`

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
