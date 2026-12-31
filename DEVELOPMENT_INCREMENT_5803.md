# Increment 5803: protect SVG page transforms

## Change

Extended `render/svg_viewport_test.go` with direct tests for `svgPageTransform`:

- Verify a non-zero/negative page origin is translated into the expected SVG-local coordinates.
- Verify explicit non-uniform viewport sizing produces the expected independent X/Y scales.
- Reject non-finite page coordinates (infinite lower-left X and NaN upper-right Y).

These tests complement Increment 5801's direct viewport-dimension tests and Increment 5802's real-corpus SVG/EPS dimension comparison.

## Validation

Initial local execution found only an expected-string mismatch: the test omitted the nine decimal places emitted by the existing SVG formatter. The expected string was corrected in commit `60ce3d97df75ecc0fc10fed0a62a7322e6996b02`; no production code changed.

**Revalidation pending.**

**Focused command:**

```sh
go test ./render -run '^TestSVGPage(Transform|Viewport)' -count=1
```

No test pass is claimed for this increment.
