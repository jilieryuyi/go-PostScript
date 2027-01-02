# Development Plan Increment 6073

## PDF reference content validation

- Support the PDF /Filter value forms used by stream dictionaries: a single name or an ordered array of names.
- Decode the currently supported ASCII85 and Flate filters in declaration order; reject unsupported filters explicitly.
- Preserve strict structural checks for duplicate keys, malformed dictionaries, invalid array members, and malformed filter names.
- Keep using paired EPS/PDF samples in eps/ps-samples as the broad reference corpus.

## Verification

- Focused Go command: go test ./render -run '^(TestPDFReferenceStreamFilterNames|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderEPSRepositoryCorpusPDFPageGeometry|TestRenderPSamplesAllPDFReferenceContent)$' -count=1 -timeout=180s.
- Local execution was not available during Increment 6073; do not treat the command as a passing result.
