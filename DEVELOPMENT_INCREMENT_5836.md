# Increment 5836 — verify filtered file-backed planar image sources

- Reviewed the latest root `debug.log`: Increment 5835's four focused VM regressions pass (`vm 0.052s`, exit 0), including the new unfiltered file-backed RGB plane case.
- Added a second end-to-end ImageType 1 `/MultipleDataSources true` regression in which each DeviceRGB plane is independently wrapped in `ASCII85Decode` followed by `FlateDecode`.
- The test verifies the decoded RGB pixel, confirms the filtered file objects and their raw caller-owned files remain open, and checks that each raw source retains the PostScript tail after its ASCII85 terminator.
- Updated the ImageType 1 operator comment to describe the now-supported string, file, and procedure source forms.
- **Local validation pending:** `go test ./vm -run '^(TestImageDictionaryMultipleDataSourcesReadsFileBackedPlanes|TestImageDictionaryMultipleDataSourcesDrainsFilteredFilePlanes|TestImageDictionaryReadsBoundedFileDataSourceAndFinishesFilter|TestReadImageFileSourcePreservesUnfilteredCurrentFileTail|TestReadImageFileSourceRejectsInvalidBounds)$' -count=1 -timeout=60s`.
- GitHub editing operations cannot execute Go tests; do not treat Increment 5836 as locally verified until the focused command passes.
