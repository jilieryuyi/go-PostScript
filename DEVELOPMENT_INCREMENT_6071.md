# Development Increment 6071

- Hardened the EPS/PDF reference test helper's stream-filter detection. It now reads only the unique top-level `/Filter` dictionary entry using the shared PDF dictionary-key scanner and decodes the PDF name token, rather than searching raw dictionary bytes for `/Filter /FlateDecode`.
- The shared scanner's validity result is also required, so malformed stream dictionaries cannot be mistaken for unfiltered streams.
- This prevents filter-like text inside literal strings, comments, and nested dictionaries from being mistaken for a stream filter. Duplicate top-level filter entries and non-name/unsupported filter values are rejected.
- Added regression fixtures for decoy filter text in a literal string, a comment, and a nested dictionary.
- Root `debug.log` was inspected and remains the stale Increment 6005 output; it does not contain current verification results.
- Local Go tests were not executed in this environment.
- Focused verification: `go test ./render -run '^(TestPDFPageContentStreamForReferenceTestIgnoresStreamTextInDictionaryValues|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderEPSRepositoryCorpusPDFPageGeometry|TestRenderPSamplesAllPDFReferenceContent)$' -count=1 -timeout=180s`.
- The supplied push excerpt still ends after large-file advisories; those advisories alone do not identify the remote rejection. The large SVG samples were left unchanged.
