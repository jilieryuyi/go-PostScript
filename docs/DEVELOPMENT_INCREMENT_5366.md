# Increment 5366 — chunked Level 1 12-bit image procedure samples

## Scope

Exercise the Level 1 operand-form `image` operator when a procedure-backed data source splits 12-bit grayscale sample bytes across independent calls. This complements the existing whole-row and incomplete-final-row cases.

## Changes

- Added a procedure source that returns `<ab>`, `<c0>`, `<12>`, and `<30>` on successive invocations, then returns an empty string.
- Asserted exact decoded grayscale pixels 171 and 18 in the image-operation snapshot.
- Production code is unchanged; this increment is a focused regression-only extension.

## Validation

- [x] Run `go test ./vm -run '^TestImageOperatorSupportsTwelveBitSamples
 -count=1 -timeout=60s` successfully (`vm` 2.573s, exit 0; root `debug.log` in commit `25af958de60f6c12df060d9339d39f98e6f559ec`).

**Status: VERIFIED BY LOCAL TESTS.**
