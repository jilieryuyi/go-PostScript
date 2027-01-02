# Increment 6041 — reject ambiguous PDF stream length dictionaries

- Tighten the test-only PDF reference stream parser to reject duplicate `/Length` entries instead of silently accepting the first value.
- Recognize all PDF delimiter characters after the `/Length` name, retaining valid adjacent dictionary-key syntax.
- Add regressions for duplicate lengths and a valid `/Length` immediately followed by `/Filter`.
- Focused validation pending: `go test ./render -run '^(TestPDFDirectStreamLengthForReferenceTest|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1`.
