# Development Increment 6018: Reject SVG Move-Only Paths

## Scope

Improve the EPS corpus SVG reference validator so a `<path>` is considered drawable only when its path data contains at least one drawing segment command. A moveto-only path (including a moveto followed only by closepath) establishes a current point but paints no segment geometry.

## Changes

- Added `validSVGPathDrawingData`, combining the existing finite-number check with detection of an SVG drawing segment command (`A`, `C`, `H`, `L`, `Q`, `S`, `T`, or `V`, in either case).
- Require a command boundary before the drawing command so arbitrary letters embedded in trailing text do not satisfy the segment check.
- Updated positive SVG fixtures to use an actual line segment.
- Added regressions for `M0 0`, `M0 0Z`, and multiple move-only subpaths.
- This change is scoped to the EPS corpus SVG reference validator; it does not alter production SVG rendering or replace a full SVG path parser.

## Validation

- **IMPLEMENTED / LOCAL VALIDATION PENDING**
- Run: `go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1`
- The available root `debug.log` contains only Increment 6005 results and does not validate this increment.
