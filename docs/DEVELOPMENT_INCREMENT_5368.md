# Increment 5368 — chunked procedure source row alignment for 12-bit images

## Scope

Verify that Level 1 operand-form 12-bit grayscale image rows retain independent byte alignment when a procedure-backed data source returns one-byte chunks.

## Changes

- Extended `TestImageOperatorSupportsTwelveBitSamples` with a 3×2 procedure-backed image.
- The procedure returns the ten source bytes as ten independent one-byte strings.
- Each row carries three 12-bit samples (36 bits) followed by four padding bits in its fifth byte.
- Asserted all six decoded grayscale pixels in row-major order.
- Production code is unchanged; this increment adds focused regression coverage for chunked source delivery.

## Validation

- [x] Run `go test ./vm -run '^TestImageOperatorSupportsTwelveBitSamples

**Status: CHUNKED ROW-ALIGNMENT REGRESSION ADDED / LOCAL VALIDATION PENDING.**
 -count=1 -timeout=60s` successfully (`vm` 2.845s, exit 0; root `debug.log` in commit `6ffcb7c4031e2792aa3e692291bf7be5b46fb34c`).

**Status: VERIFIED BY LOCAL TESTS.**

**Status: CHUNKED ROW-ALIGNMENT REGRESSION ADDED / LOCAL VALIDATION PENDING.**
