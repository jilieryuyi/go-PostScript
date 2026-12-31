# Development Increment 5817

## Scope

Accelerate repeated raster clipping checks without changing PostScript clipping semantics.

## Changes

- Added an immutable, cached device-space bounding box to internally constructed `graphics.ClipRegion` values.
- Compute the bounds once when `clip` or `rectclip` creates a region, and preserve the cached bounds when clip snapshots are cloned.
- Reject sample points strictly outside the cached bounds before calling the existing `pointInPath` winding/even-odd predicate.
- Keep exact boundary points on the existing predicate path. Uncached externally constructed/internal test regions also retain the original exact behavior.
- Added tests comparing cached clipping against `pointInPath` over a grid for both nonzero and even-odd rules, plus uncached and empty-region coverage.

## Validation

Not run in this environment. The focused tester command for this increment is:

```sh
go test ./graphics -run '^TestClipContainsPaths(BoundsPreserveExactWindingResults|UncachedAndEmptyRegions)$' -count=1
```

The previous root `debug.log` still reports a 300-second render-suite timeout in affine stroke rasterization. This increment targets the repeated clip-path edge traversal visible in that stack; its performance effect and the full EPS corpus outcome remain unverified until the focused test and corpus test are run.

## Boundary

This change is only a conservative broad-phase rejection. It does not alter path flattening, edge inclusion, winding accumulation, even-odd crossing counts, stroke geometry, or image sampling.
