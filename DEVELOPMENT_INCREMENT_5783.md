# Increment 5783: bounded PDF reference sampling across EPS corpus

## Changes

Expanded the PDF page-geometry regression from the filled-icon directory to the full `eps` tree. It discovers same-directory, same-stem `.eps`/`.pdf` pairs across all corpus directories, then selects up to four deterministic, evenly spaced pairs per directory. This covers the repository's icon, sample, and themed EPS collections while bounding runtime instead of attempting thousands of full renders in one unit test. Each selected pair retains the existing source parsing, reference PDF signature/MediaBox, generated PDF content-stream, and generated page-bounds checks.

## Validation

- Latest supplied root debug.log pulled Increment 5782 and ran only the focused VM `rlineto` tests (`vm 0.053s`, exit 0). It did not run the PDF indexing or render tests.
- Validation pending: `go test ./render -run '^(TestIndexEPSPDFReferences|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=120s`.
- No local Go execution was performed in this GitHub editing session; no pass is claimed for Increment 5783.
