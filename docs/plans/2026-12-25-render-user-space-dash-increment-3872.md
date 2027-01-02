# Increment 3872 — user-space dash metric for raster strokes

Date: 2026-12-25

## Motivation

PostScript dash lengths and phase are expressed in user-space units. The path model stores transformed device-space points, so measuring dash progress directly from device-space segment length made nonuniform scaling and shear alter the apparent pattern incorrectly.

## Implementation

- During raster dash splitting, invert the scale-normalized linear part of the active CTM at stroke time; the relative determinant test distinguishes ill-conditioned transforms from small but well-conditioned uniform scales.
- Map each device-space segment vector through that inverse to obtain its user-space traversal length.
- Consume the dash pattern and phase in user-space distance.
- Interpolate each dash boundary along the original device-space segment using the corresponding user-distance fraction, preserving the device-space path geometry.
- Retain existing odd-pattern duplication, per-subpath phase restart, zero-length behavior, and closed-path seam merging.

## Tests

Added to `graphics/state_test.go`:
- `TestDashRasterizationUsesUserSpaceUnderNonUniformCTM`
- `TestDashRasterizationUsesInverseShearMetric`
- `TestDashRasterizationHandlesSmallUniformCTMScale`

## Known limitations

- Singular or near-singular CTMs currently fall back to device-space dash distance; exact PostScript behavior needs a separate decision and tests.
- SVG/PDF backends still serialize the source dash pattern while path coordinates are device-space. They need a transform-aware vector stroke representation (likely pre-split stroke runs or preserved user-space geometry/CTM) to match raster output under nonuniform transforms.
- This does not change stroke width or full CTM behavior.

## Validation

The user reported `go test ./... -json -timeout=300s` passed on HEAD `bfca522e` before this increment. Run after syncing this revision:
```sh
gofmt -w graphics/state.go graphics/state_test.go
go test ./graphics
go test ./... -json -timeout=300s
```
Do not mark Increment 3872 tested until the exact revision passes.
