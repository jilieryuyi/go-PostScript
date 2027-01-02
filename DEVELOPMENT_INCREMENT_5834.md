# Increment 5834 — bound ImageType 1 file-source regression coverage

- Reviewed the latest repository-root `debug.log`: the focused VM test was blocked at compilation by the `int`/`int64` byte-limit comparison in Increment 5832.
- Confirmed Increment 5833 fixes that comparison by widening the positive byte count before comparing it with the raster limit.
- Added a VM regression proving that reading a bounded image payload from an ordinary, unfiltered `currentfile` leaves the following PostScript bytes unread and does not close the caller-owned file.
- Added invalid-bound regressions for a nil execution context, a zero-length payload, and a payload above the configured raster byte limit. These checks fail before file access or allocation.
- The existing chained ASCII85Decode/FlateDecode integration test continues to cover filter EOF draining and preservation of the following raw PostScript token.
- **Local validation pending:** `go test ./vm -run '^(TestImageDictionaryReadsBoundedFileDataSourceAndFinishesFilter|TestReadImageFileSourcePreservesUnfilteredCurrentFileTail|TestReadImageFileSourceRejectsInvalidBounds)$' -count=1 -timeout=60s`.
- GitHub editing operations cannot execute Go tests; do not treat these new regressions as locally verified until the focused command passes.
