# Increment 5801: protect fractional SVG page-space geometry

## Change

Added `render/svg_viewport_test.go` with focused tests for `svgPageViewport`:

- A page with negative/non-zero lower-left origin and fractional HiResBoundingBox dimensions must preserve exact page-space width and height (99.75 × 100.5) in default vector output.
- Zero-width, zero-height, infinite-coordinate, and NaN-coordinate page boxes must return `ErrInvalidOptions`.

This targets a vector fidelity boundary: default SVG output should preserve fractional DSC geometry rather than inherit integer raster rounding.

## Validation

Pending local execution:

```sh
go test ./render -run '^TestSVGPageViewport' -count=1
```

Increment 5800 was verified separately by the latest root `debug.log`: all 7,823 EPS/SVG pairs were accounted for and all 44 sampled EPS/PDF geometry tests passed.
