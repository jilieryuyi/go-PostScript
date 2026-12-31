# Increment 5803: protect SVG page transforms

## Change

Extended `render/svg_viewport_test.go` with direct tests for `svgPageTransform`:

- Verify a non-zero/negative page origin is translated into the expected SVG-local coordinates.
- Verify explicit non-uniform viewport sizing produces the expected independent X/Y scales.
- Reject non-finite page coordinates (infinite lower-left X and NaN upper-right Y).

These tests complement Increment 5801's direct viewport-dimension tests and Increment 5802's real-corpus SVG/EPS dimension comparison.

## Validation

**Pending local execution.** The latest supplied `debug.log` predates this test addition and did not include `TestSVGPageViewport`.

**Focused command:**

```sh
go test ./render -run '^TestSVGPage(Transform|Viewport)' -count=1
```

No test pass is claimed for this increment.
