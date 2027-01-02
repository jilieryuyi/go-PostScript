# Development Status Increment 6072

- Added `pdfReferenceStreamFilterName` and routed PDF reference content extraction through it.
- Added unit cases for plain/absent filter, escaped `FlateDecode`, intervening comments, string/comment/nested-dictionary decoys, duplicate filters, unsupported arrays, non-name values, and malformed dictionaries.
- Added an end-to-end escaped-name FlateDecode extraction fixture.
- Source/test commits: `7dc577f07ace8aa7105e7e634dfd9a1aeffc7a1c`, `11a68bdf1beaf67d3d9f4de68a56fc6c3b41484f`.
- Root `debug.log` SHA `b3c381c92b5ac219437d7240149d8912c163158b` is still the Increment 6005 output.
- Local Go tests were not executed.
- Focused command: `go test ./render -run '^(TestPDFReferenceStreamFilterName|TestPDFPageContentStreamForReferenceTestIgnoresStreamTextInDictionaryValues|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderEPSRepositoryCorpusPDFPageGeometry|TestRenderPSamplesAllPDFReferenceContent)$' -count=1 -timeout=180s`.
- The supplied push excerpt ends before the actual remote rejection; oversized SVG warnings alone do not identify its cause.
