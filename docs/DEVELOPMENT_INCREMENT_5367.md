# Increment 5367 — 12-bit grayscale row byte alignment

## Scope

Verify that Level 1 operand-form 12-bit grayscale image samples are byte-aligned independently at every row boundary, including rows whose sample bit count is not a multiple of eight.

## Changes

- Extended `TestImageOperatorSupportsTwelveBitSamples` to support variable surface dimensions.
- Added a 3×2 string-backed image with three 12-bit samples per row. Each row contains 36 sample bits and therefore occupies five bytes, with four padding bits at the end of each row.
- Asserted all six decoded grayscale pixels in row-major order.
- Production code is unchanged; this is a focused regression-only increment.

## Validation

- [x] Run `go test ./vm -run '^TestImageOperatorSupportsTwelveBitSamples
 -count=1 -timeout=60s` successfully (`vm` 2.902s, exit 0; root `debug.log` in commit `210b87c65d1e4977efd39a0ffe5358c3320ef42b`).

**Status: VERIFIED BY LOCAL TESTS.**
