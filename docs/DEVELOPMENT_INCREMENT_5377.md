# Development increment — all-procedure planar 12-bit uneven-chunk partial-row EOF

Date: 2026-12-30

## Verified prerequisite

The supplied root `debug.log` records a successful run of `TestColorImageOperatorPlanar12BitMixedSourcesPartialRowEOFPreservesCommonRows` (vm 3.508s, exit 0). Its six mixed string/procedure masks validate the common complete row, discarded partial row, image snapshot, and VM stack cleanup.

## New coverage

Added `TestColorImageOperatorPlanar12BitAllProcedureSourcesUnevenChunkPartialRowEOF`. All three planar components are procedure-backed, but their chunk boundaries differ:

- red: 1 + 1 + 2 bytes;
- green: 2 + 2 bytes;
- blue: 4 bytes.

Each plane supplies three bytes for its complete first scanline and one byte of the second scanline, then returns an empty string as EOF. The test asserts the retained white row, transparent incomplete row, raster surface and image-operation snapshot pixels, and operand/interpreter/context execution-stack restoration.

## Validation pending

```sh
go test ./vm -run '^TestColorImageOperatorPlanar12BitAllProcedureSourcesUnevenChunkPartialRowEOF$' -count=1 -timeout=60s
```

