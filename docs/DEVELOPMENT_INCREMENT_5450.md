# Development increment — cross-backend planar 12-bit EOF before the first complete row

Date: 2026-12-30

## Validation review

The latest root `debug.log` confirms that the preceding VM regression passed:

```text
go test ./vm -run '^TestColorImageOperatorPlanar12BitProcedureEOFBeforeFirstCompleteRowEachComponent$' -count=1 -timeout=60s
ok github.com/jilieryuyi/go-PostScript/vm 1.602s
exit 0
```

## Change

Added `TestRenderEPSPlanarColorImage12BitProcedureEOFBeforeFirstCompleteRowAcrossBackends` to `render/colorimage_planar_12bit_partial_row_test.go`.

The test exercises red-, green-, and blue-shortest planar procedure sources independently. The shortest plane returns one byte—less than the three-byte scanline for a 2-pixel 12-bit plane—then EOF. The other planes provide complete data.

Assertions cover fully transparent PNG and SVG pixels, JPEG white-background compositing, zero-valued PDF DeviceRGB samples, and an all-zero PDF soft mask. This verifies that no partial component row leaks into any output backend.

No production code changed.

## Validation

Pending local execution:

```sh
go test ./render -run '^TestRenderEPSPlanarColorImage12BitProcedureEOFBeforeFirstCompleteRowAcrossBackends$' -count=1 -timeout=60s
```

No pass is claimed for the new render regression.
