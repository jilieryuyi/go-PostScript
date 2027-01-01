# Increment 5938 — reject non-finite SVG point-list coordinates

## Change

- Apply the existing finite-coordinate guard to SVG `polyline` and `polygon` point lists, not only `path` data.
- Reject NaN, Infinity, and exponent-overflow coordinates so malformed point lists cannot make an otherwise empty SVG reference appear drawable.
- Add negative regressions for both element types and positive scientific-notation / signed-coordinate cases.

## Validation

The user-provided root `debug.log` confirms `TestValidateEPSCorpusSVGReference` and `TestEPSRepositoryCorpusSVGReferenceCoverage` both pass after syncing commit `e5e7cc5e9` (`render 71.549s`, exit 0). This run includes the new polyline/polygon finite-coordinate subtests. Increment 5938 is locally verified.

```sh
go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1
```
