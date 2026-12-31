# Increment 5835 — support file-backed ImageType 1 planar sources

- Reviewed the latest repository-root `debug.log`: Increment 5834's focused VM regressions all pass (`vm 1.397s`, exit 0). The log confirms the byte-limit compile fix and the unfiltered-currentfile tail/ownership checks.
- Extended ImageType 1 `/MultipleDataSources true` DeviceRGB arrays to accept readable file objects in addition to strings and procedures.
- Each file-backed plane is read with the existing bounded ImageType 1 file reader, so packed plane length is checked, filter-backed streams are drained to their filter EOF, and caller-owned files remain open.
- Mixed arrays of strings, files, and procedures continue through the existing plane interleaving and procedure continuation paths; already-read file planes are skipped when the continuation advances.
- Added a VM regression using three independent file-backed planes. It checks the resulting RGB pixel, verifies each source file remains open, and confirms bytes after each plane remain unread.
- **Local validation pending:** `go test ./vm -run '^(TestImageDictionaryMultipleDataSourcesReadsFileBackedPlanes|TestImageDictionaryReadsBoundedFileDataSourceAndFinishesFilter|TestReadImageFileSourcePreservesUnfilteredCurrentFileTail|TestReadImageFileSourceRejectsInvalidBounds)$' -count=1 -timeout=60s`.
- GitHub editing operations cannot execute Go tests; do not treat Increment 5835 as locally verified until the focused command passes.
