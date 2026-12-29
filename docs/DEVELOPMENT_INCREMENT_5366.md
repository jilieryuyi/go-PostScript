# Increment 5366 — chunked Level 1 12-bit image procedure samples

## Scope

Exercise the Level 1 operand-form `image` operator when a procedure-backed data source splits 12-bit grayscale sample bytes across independent calls. This complements the existing whole-row and incomplete-final-row cases.

## Changes

- Added a procedure source that returns `<ab>`, `<c0>`, `<12>`, and `<30>` on successive invocations, then returns an empty string.
- Asserted exact decoded grayscale pixels 171 and 18 in the image-operation snapshot.
- Production code is unchanged; this increment is a focused regression-only extension.

## Validation

- [ ] Run `go test ./vm -run '^TestImageOperatorSupportsTwelveBitSamples$' -count=1 -timeout=60s` on the local Go 1.26 checkout.
- Do not claim this test passed until its local output is recorded.

**Status: REGRESSION ADDED / LOCAL VALIDATION PENDING.**
