# Development Increment 6070

- Hardened the EPS/PDF reference stream test helper to locate the actual top-level `stream` keyword with the production PDF lexical scanner instead of a raw byte substring search.
- Added regression fixtures where the word `stream` occurs on its own line inside a PDF literal string and in a comment after the stream dictionary. The helper must skip both and extract the actual stream payload.
- This prevents a false stream marker in dictionary text or trivia from corrupting the calculated dictionary boundary and invalidating otherwise well-formed same-name PDF references.
- Root `debug.log` was inspected and remains the stale Increment 6005 output; no current test results are available.
- Local Go tests were not executed in this environment.
- Focused verification: `go test ./render -run '^(TestPDFPageContentStreamForReferenceTestIgnoresStreamTextInDictionaryValues|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderEPSRepositoryCorpusPDFPageGeometry|TestRenderPSamplesAllPDFReferenceContent)$' -count=1 -timeout=180s`.
- The supplied Git push excerpt still ends after large-file advisories; no large sample files were modified.
