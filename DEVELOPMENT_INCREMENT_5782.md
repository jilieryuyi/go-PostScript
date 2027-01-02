# Increment 5782: regression-test EPS/PDF reference indexing

## Changes

Extracted the case-insensitive PDF filename index into `indexEPSPDFReferences` and added focused regression coverage for mixed-case extensions/stems, duplicate normalized stems, and ignoring non-PDF files. The corpus integration test uses the same helper, so these tests exercise the exact matching logic used when discovering real EPS/PDF pairs.

## Validation

- Latest supplied root debug.log ran the focused VM `rlineto` tests only (`vm 0.073s`, exit 0); it did not run the PDF corpus test or the new index unit test.
- Validation pending: `go test ./render -run '^(TestIndexEPSPDFReferences|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=120s`.
- No local Go execution was performed in this GitHub editing session; no pass is claimed for Increment 5782.
