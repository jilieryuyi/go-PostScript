# Increment 5912 — enforce exact resampling transpose symmetry

## Findings

The first property-test run found one-level grayscale differences in several transposed image-size combinations. The differences occurred at half-value rounding boundaries because floating-point overlap products and accumulation order varied when the axes were transposed.

## Change

- Add deterministic property-style coverage for all source and destination widths/heights from 1 through 6 (1,296 dimension combinations).
- Require exact preservation of constant grayscale planes and transpose symmetry.
- Express per-axis overlap in integer destination-grid units before combining weights, avoiding floating-point summation-order drift for rational pixel footprints.

## Validation

Pending local validation after the correction:

`go test ./render -run '^TestAreaAverageGrayForReference(Properties)?$' -count=1 -timeout=60s`
