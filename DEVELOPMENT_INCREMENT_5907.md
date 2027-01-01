# Increment 5907 — cover fractional vertical-only resampling

## Change

- Added a 1×3 to 1×2 grayscale case with fractional vertical pixel footprints and exact expected averages.
- This mirrors the existing 3×1 to 2×1 horizontal-only case, independently checking vertical overlap weighting without horizontal resampling.

## Validation

Local validation is pending. Run:

`go test ./render -run '^TestAreaAverageGrayForReference$' -count=1`
