# Development Increment 6072

- Extracted the reference-test stream filter parsing into `pdfReferenceStreamFilterName`, which reports the unique top-level PDF `/Filter` name, absence, or a structural/value error.
- The helper requires a valid outer stream dictionary, rejects duplicate top-level filter keys and non-name/array filter values that this reference decoder does not support, and ignores decoys in comments, literal strings, and nested dictionaries.
- Added focused cases for absent and ordinary filters, escaped PDF Name `/Flate#44ecode`, comments between key and value, decoys, duplicate keys, unsupported array values, non-name values, and unterminated dictionaries.
- Added an end-to-end FlateDecode extraction case using the escaped filter name.
- Root `debug.log` remains the stale Increment 6005 test output; no current test result is available there.
- Local Go tests were not executed in this environment.
- Focused verification: `go test ./render -run '^(TestPDFReferenceStreamFilterName|TestPDFPageContentStreamForReferenceTestIgnoresStreamTextInDictionaryValues|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderEPSRepositoryCorpusPDFPageGeometry|TestRenderPSamplesAllPDFReferenceContent)$' -count=1 -timeout=180s`.
- The supplied push excerpt is truncated after large-file advisories; those warnings do not establish the cause of the push failure. Large SVG samples were not changed.
