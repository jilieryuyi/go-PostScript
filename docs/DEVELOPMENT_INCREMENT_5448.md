# Development increment — cross-backend planar 12-bit uneven-chunk EOF

Date: 2026-12-30

## Change

Added `TestRenderEPSPlanarColorImage12BitUnequalProcedureChunkEOFEachComponent` in `render/colorimage_planar_12bit_partial_row_test.go`.

The test covers three EPS cases in which red, green, or blue independently becomes the shortest all-procedure planar source. The shortest plane returns four one-byte chunks: three bytes for one complete 12-bit RGB scanline and one byte of an incomplete next scanline. The other two planes return three 3-byte chunks each. Each procedure then returns an empty string to signal EOF.

For each case, the test verifies:
- PNG and embedded SVG raster pixel values and transparency.
- JPEG dimensions and approximate channel averages after white-background compositing.
- PDF DeviceRGB samples and soft-mask alpha samples.

No production code changed.

## Validation

Pending local execution:

```sh
go test ./render -run '^TestRenderEPSPlanarColorImage12BitUnequalProcedureChunkEOFEachComponent$' -count=1 -timeout=60s
```

No pass is claimed for this new test.
