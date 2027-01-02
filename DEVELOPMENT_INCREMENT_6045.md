# Development Increment 6045 — escaped PDF name parsing

- Decode valid PDF name #xx escapes before matching the top-level /Length key.
- Recognize NUL, HT, LF, FF, CR, and SP as PDF whitespace around direct integer values and name tokens.
- Add regressions for escaped names, mixed-case hexadecimal escapes, escaped duplicate keys, and the complete whitespace set.
- Status: IMPLEMENTED / LOCAL VALIDATION PENDING. The connected GitHub session cannot execute Go tests.

Focused command: `go test ./render -run '^(TestPDFDirectStreamLengthForReferenceTest|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1`
