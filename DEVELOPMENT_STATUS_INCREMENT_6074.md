# Development Status Increment 6074

- Hardened the PDF reference-test `ASCII85Decode` stage used when inspecting same-name PDF references.
- Strip the full PDF whitespace set from ASCII85 payloads, including NUL, tab, form feed, CR, LF, and space; the Go ASCII85 decoder otherwise handles a narrower whitespace subset.
- Require the PDF ASCII85 `~>` end-of-data marker and reject non-whitespace bytes after it.
- Added direct valid/malformed decoder cases and an ASCII85Decode→FlateDecode filter-array fixture containing embedded PDF whitespace.
- Source/test commit: `566910e6268a7b760290ec6532304dd15cab6cea`.
- Local Go tests have not been executed through the GitHub editing connection; no test pass is claimed.
- Focused validation command:

```sh
go test ./render -run '^(TestDecodePDFASCII85ForReferenceTest|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams)$' -count=1
```

- The large-SVG push warning remains a warning, not a confirmed cause of the earlier push failure. The exact remote rejection is still unknown because the supplied push output was truncated; this increment does not modify or re-stage corpus assets.
