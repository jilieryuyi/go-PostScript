# Development Increment 6021: Normalize Sub-unit Vector Miter Limits

## Problem

PostScript accepts positive miter limits below 1. SVG and PDF vector output formats require a serialized miter limit of at least 1. Passing a sub-unit value through unchanged can produce invalid vector output or an invalid PDF miter-limit operator value.

## Implementation

- Added shared `normalizeVectorMiterStyle` logic in the render package.
- A sub-unit miter limit with a miter join is serialized as an explicit bevel join with miter limit 1, preserving the effective PostScript behavior that every miter join bevels.
- Round and bevel joins retain their join style; their serialized miter limit is raised to 1.
- SVG and PDF validate the original value as finite and positive before normalization, so normalization cannot hide invalid values.
- Added an EPS integration regression that exercises both SVG and PDF output with `0.5 setmiterlimit`.
- Added table-driven coverage for miter, round, and bevel joins below, at, and above the legal output threshold.

## Validation

Local validation remains pending. Run:

```sh
go test ./render -run '^(TestVectorBackendsNormalizeSubunitMiterLimit|TestNormalizeVectorMiterStyle)$' -count=1
```

The repository-root `debug.log` currently contains an older Increment 6005 test run and is not evidence for this increment.
