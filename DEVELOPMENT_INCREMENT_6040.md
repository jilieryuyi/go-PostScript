# Increment 6040 — correct PDF length whitespace token parsing

- Correct the Go whitespace escape literals in the strict direct /Length parser introduced in Increment 6039, preserving tab, CR, and LF recognition as actual PDF whitespace.
- Focused validation pending: go test ./render -run '^(TestPDFDirectStreamLengthForReferenceTest|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1.
