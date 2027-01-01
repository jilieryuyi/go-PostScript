# Increment 5910 — cover half-value grayscale resampling rounding

## Change

- Add exact-half averaging cases to the existing area-resampling table.
- Verify that grayscale averages of 0.5 and 1.5 round upward to 1 and 2 respectively, matching the helper's explicit `math.Round` contract.
- Keep the cases in the existing render reference test file rather than creating another test file.

## Validation

Verified by the repository-root `debug.log`: `TestAreaAverageGrayForReference` passed (`render 4.067s`, exit 0), including the 0.5→1 and 1.5→2 round-half-up cases. The same run also exercises the helper's existing area-average fixtures.



`go test ./render -run '^TestAreaAverageGrayForReference$' -count=1`
