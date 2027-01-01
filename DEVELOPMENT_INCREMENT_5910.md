# Increment 5910 — cover half-value grayscale resampling rounding

## Change

- Add exact-half averaging cases to the existing area-resampling table.
- Verify that grayscale averages of 0.5 and 1.5 round upward to 1 and 2 respectively, matching the helper's explicit `math.Round` contract.
- Keep the cases in the existing render reference test file rather than creating another test file.

## Validation

Local validation is pending. Run:

`go test ./render -run '^TestAreaAverageGrayForReference$' -count=1`
