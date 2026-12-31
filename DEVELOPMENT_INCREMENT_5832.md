# Increment 5832 — read ImageType 1 image data from bounded filter files

- Confirmed the latest root `debug.log` reports the Increment 5831 focused filter regression passing (`go test ./vm -run '^TestFilterOperator' -count=1 -timeout=60s`, VM 1.400s).
- Added readable File support for ImageType 1 dictionary `/DataSource`, retaining the existing pixel/packed-byte limits and reading exactly the calculated image payload size.
- Do not close caller-owned DataSource files. After the exact payload is read, drain only files created by the supported ASCII85/Flate filter operators; this makes the filter reach its terminal EOF and consume `~>` without consuming following PostScript bytes from an ordinary `currentfile`.
- Added a VM integration regression that composes ASCII85Decode and FlateDecode, supplies the resulting file through `currentfile` as an image dictionary DataSource, verifies the decoded gray pixel, and checks that the raw source remains positioned at the following PostScript token.
- File-backed `MultipleDataSources` planes and the five-operand shorthand image/colorimage forms remain outside this increment.
- **Validation pending:** `go test ./vm -run '^TestImageDictionaryReadsBoundedFileDataSourceAndFinishesFilter$' -count=1 -timeout=60s`. The GitHub editing environment cannot execute Go tests.
