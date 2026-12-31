# Development Increment 5818: contour-aware clipping bounds

## Change
- Cache a device-space bounding box for each clipping subpath in addition to the whole-region bound.
- During exact winding evaluation, skip a contour only when its Y extent excludes the sample or its maximum X is not to the right of the sample. Contours to the right remain eligible because they can affect winding and even-odd parity.
- Preserve exact edge/crossing calculations for every eligible contour.
- Copy the cache slice when cloning clip snapshots; malformed non-finite geometry disables all cached bounds and uses the original exact path predicate.

## Validation
- Added per-contour bound assertions to the existing winding-equivalence grid test, which compares cached results with the uncached exact predicate for nonzero and even-odd rules.
- Not run in the authoring environment. Run the focused graphics test before relying on this optimization:
  `go test ./graphics -run '^TestClipContainsPaths(BoundsPreserveExactWindingResults|UncachedAndEmptyRegions)$' -count=1`

## Context
The latest tester log checked out commit `3cc3a6657bc4c38cf20408645002cbce9ac283ff`; graphics tests passed there, but the render package still timed out during the repository EPS corpus test. This increment narrows contour work for multi-contour clips; it does not claim the corpus timeout is resolved.
