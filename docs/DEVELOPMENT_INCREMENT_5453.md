# Development Increment 5453 — Byte-chunked chunky RGB 12-bit EOF across render backends

## Context

Increment 5452 added and locally validated a VM regression for interleaved 12-bit RGB (`false 3 colorimage`) whose procedure returns one byte per invocation. It supplies one complete 108-bit scanline, two bytes of the next scanline, then an empty string to signal EOF.

## Changes

Added `TestRenderEPSChunkyColorImage12BitByteChunkedMultiPixelRowEOFAcrossBackends` in `render/colorimage_chunky_12bit_premature_end_test.go`.

The test drives the same byte-at-a-time source through all four output paths:

- PNG: checks all three retained RGB pixels and transparency of the incomplete row.
- SVG: decodes the embedded PNG and checks the same pixels.
- JPEG: checks dimensions and that the incomplete transparent row is composited onto white.
- PDF: checks the exact decoded DeviceRGB sample stream.

## Validation

The preceding VM test passed in the latest user-provided root `debug.log` (exit 0).

The new render regression has not yet been run locally. No pass is claimed.

Focused command:

```bash
go test ./render -run '^TestRenderEPSChunkyColorImage12BitByteChunkedMultiPixelRowEOFAcrossBackends$' -count=1 -timeout=60s
```

## Compile blocker discovered during validation

The latest root `debug.log` shows the focused render command failed before executing any test. Go's format checking found two pre-existing malformed `fmt.Sprintf` calls in `render/colorimage_planar_12bit_partial_row_test.go`: each procedure format string has four `%s` directives but only three arguments. Commit `17bc3bc1` supplies the missing fourth `name` argument in both calls. The focused chunky render test must be rerun; no pass is claimed.
