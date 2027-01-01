# Increment 5938 — reject non-finite SVG point-list coordinates

## Change

- Apply the existing finite-coordinate guard to SVG `polyline` and `polygon` point lists, not only `path` data.
- Reject NaN, Infinity, and exponent-overflow coordinates so malformed point lists cannot make an otherwise empty SVG reference appear drawable.
- Add negative regressions for both element types and positive scientific-notation / signed-coordinate cases.

## Validation

Implementation and regression tests are committed to `main`. Local execution is pending; do not mark this increment verified until the focused command passes:

```sh
go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1
```
