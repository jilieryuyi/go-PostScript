# Development increment 4551 — affine raster stroke regressions

## Changes

- Fixed the graphics-state restore test's sample coordinate. The saved 2x CTM and 3-unit user-space line width imply a 6-device-pixel stroke; sampling at y=8 was inside the valid stroke footprint. The negative sample now uses y=9.
- Added a half-device-pixel minimum radius for affine raster strokes whose transformed normal width is subpixel. The adjustment is limited to raster sampling; vector paint operations retain the original user-space width and CTM.
- Increased the reflected nonuniform EPS round-cap/join fixture's stroke width to make cap/join differences observable on the existing integer pixel grid.

## Validation

Not run in the GitHub editing environment. Run:

```sh
go test ./graphics -run 'TestGraphicsStateSaveRestoreExcludesCurrentPath|TestDashRasterizationHandlesSmallUniformCTMScale' -count=1
go test ./render -run TestRenderEPSRoundDashedStrokeUnderReflectedNonUniformCTMAcrossBackends -count=1
go test ./... -json -timeout=300s
go vet ./...
```

