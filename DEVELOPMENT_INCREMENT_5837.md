# Increment 5837 — mix file and procedure planar image sources

- Reviewed the latest root `debug.log`: Increment 5836's five focused ImageType 1 regressions pass (`vm 0.052s`, exit 0). The preceding file-backed plane regression also passes (`vm 1.369s`, exit 0).
- Added `TestImageDictionaryMultipleDataSourcesMixesFileAndProcedurePlanes`, an interpreter-level DeviceRGB ImageType 1 test combining a live `currentfile` source, a procedure returning the green plane, and a string blue plane.
- The test asserts the exact rendered RGB pixel, an empty operand stack after execution, continued ownership/readability of the caller's currentfile, and preservation of the PostScript tail after the file-backed plane.
- This specifically exercises the asynchronous procedure continuation after a file plane has already been consumed, rather than only testing three independent file planes.
- **Local validation pending:** `go test ./vm -run '^(TestImageDictionaryMultipleDataSourcesMixesFileAndProcedurePlanes|TestImageDictionaryMultipleDataSourcesReadsFileBackedPlanes|TestImageDictionaryMultipleDataSourcesDrainsFilteredFilePlanes|TestImageDictionaryReadsBoundedFileDataSourceAndFinishesFilter|TestReadImageFileSourcePreservesUnfilteredCurrentFileTail|TestReadImageFileSourceRejectsInvalidBounds)$' -count=1 -timeout=60s`.
- GitHub editing operations cannot execute Go tests; do not treat Increment 5837 as locally verified until the focused command passes.
