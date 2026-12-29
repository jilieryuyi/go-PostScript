# Development increment — 12-bit ImageType 1 procedure-plane EOF positions

Date: 2026-12-30

## Evidence reviewed

The repository-root `debug.log` reports that `TestRenderEPSImageType1MultipleDataSources12BitPartialRowEOFAcrossBackends` passed on the user's checkout: package `render` completed in 3.471s and the command exited 0.

## Change

Added `TestRenderEPSImageType1MultipleDataSources12BitProcedurePlaneEOFAcrossBackends`. It runs the ImageType 1 DeviceRGB 12-bit partial-row EOF scenario three times, moving the procedure-backed source through red, green, and blue. Each procedure returns uneven byte chunks, one complete scanline, a fragment of the next scanline, and an empty-string EOF marker.

Each subtest checks decoded PNG/SVG pixels, JPEG white-background compositing, PDF RGB samples, and the PDF soft mask. This isolates component-position handling without changing production code.

## Validation

Pending user execution:

```sh
go test ./render -run '^TestRenderEPSImageType1MultipleDataSources12BitProcedurePlaneEOFAcrossBackends$' -count=1 -timeout=60s
```
