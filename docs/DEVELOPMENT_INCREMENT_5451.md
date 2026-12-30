# Development increment — mixed-source planar 12-bit early EOF

Date: 2026-12-30

## Test-log review

The latest root `debug.log` records a successful checkout update to `d617dee9` and this VM test result:

```text
go test ./vm -run '^TestColorImageOperatorPlanar12BitProcedureEOFBeforeFirstCompleteRowEachComponent$' -count=1 -timeout=60s
ok github.com/jilieryuyi/go-PostScript/vm 0.043s
exit 0
```

The log does not contain execution of the Increment 5450 render regression. That test remains pending and is not reported as passing.

## Change

Added `TestRenderEPSPlanarColorImage12BitMixedSourcesEOFBeforeFirstCompleteRowAcrossBackends` to `render/colorimage_planar_12bit_partial_row_test.go`.

The matrix covers all seven non-empty combinations of string-backed and procedure-backed planar sources. For each combination, every procedure-backed component is independently selected as the shortest source, returning one byte before EOF—less than the three-byte scanline. This produces 12 shortest-plane scenarios.

Each scenario checks PNG/SVG transparency, JPEG white-background compositing, PDF DeviceRGB samples, and PDF soft-mask samples. No partial component row should become visible.

No production code changed.

## Validation

Pending local execution of both render regressions:

```sh
go test ./render -run '^(TestRenderEPSPlanarColorImage12BitProcedureEOFBeforeFirstCompleteRowAcrossBackends|TestRenderEPSPlanarColorImage12BitMixedSourcesEOFBeforeFirstCompleteRowAcrossBackends)$' -count=1 -timeout=60s
```

