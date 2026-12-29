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

- [ ] Run `go test ./vm -run '^TestImageOperatorSupportsTwelveBitSamples$' -count=1 -timeout=60s` locally.
- Do not mark this increment verified until the local result is recorded.

**Status: CHUNKED ROW-ALIGNMENT REGRESSION ADDED / LOCAL VALIDATION PENDING.**
