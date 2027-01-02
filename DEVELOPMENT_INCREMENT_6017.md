# Development Increment 6017: Strict SVG Line Coordinate Validation

## Scope

Harden the SVG reference-corpus validator so each `<line>` coordinate attribute contains exactly one finite numeric value, optionally followed by a supported SVG length unit. The generic path-number scanner could previously find a valid number inside malformed values such as `1garbage` or accept multiple numbers in one coordinate field.

## Changes

- Added an anchored numeric-token matcher and `validSVGCoordinate` helper.
- Require exactly one finite numeric value for each of `x1`, `y1`, `x2`, and `y2`.
- Preserve valid SVG length suffixes: `px`, `pt`, `pc`, `mm`, `cm`, `in`, `em`, `ex`, and `%`.
- Added regressions for multiple tokens, trailing text, trailing commas, malformed suffixes, and valid unit-bearing coordinates.
- This change is scoped to the EPS corpus SVG reference validator; it does not alter production SVG rendering.

## Validation

- **IMPLEMENTED / LOCAL VALIDATION PENDING**
- Run: `go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1`
- The available root `debug.log` contains only Increment 6005 results and does not validate this increment.
