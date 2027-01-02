# Development Increment 6046 — literal string scanner regressions

## Changes
- Added a nested-literal-string regression containing fake `/Length` text.
- Added an escaped-closing-parenthesis regression containing fake `/Length` text.
- No production conversion behavior changed; this increment strengthens the PDF reference parser's lexical test coverage.

## Validation
The repository root debug.log still contains only an older Increment 6005 run. The connected GitHub editing session cannot execute Go tests, so local validation remains pending.

Focused command:
`go test ./render -run '^(TestPDFDirectStreamLengthForReferenceTest|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1`

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
