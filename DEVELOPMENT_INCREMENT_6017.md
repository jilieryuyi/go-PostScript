# Development Increment 6017: Strict SVG Line Coordinate Validation

## Scope

Harden the SVG reference-corpus validator so each `<line>` coordinate attribute is exactly one finite SVG numeric operand, optionally followed by a supported length unit. Previously, the generic path-number scanner could find a valid number inside a malformed attribute such as `1garbage` or accept multiple numbers in one coordinate field.

## Changes

- Added an anchored numeric-token matcher and `validSVGCoordinate` helper; valid SVG length suffixes (`px`, `pt`, `pc`, `mm`, `cm`, `in`, `em`, `ex`, `%`) remain accepted.
- Require exactly one finite numeric value for each of `x1`, `y1`, `x2`, and `y2`.
- Added regressions for multi-token values, trailing text, trailing commas, malformed suffixes, and multi-token values; valid unit-bearing coordinates are accepted.
- Kept the change scoped to the EPS corpus SVG reference validator; it does not alter production SVG rendering.

## Validation

- **IMPLEMENTED / LOCAL VALIDATION PENDING**
- Run: `go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1`
- The currently available root `debug.log` contains only Increment 6005 results and does not validate this increment.
