# Increment 5369 — chunked procedure data for dictionary-form 12-bit images

## Scope

Exercise 12-bit row byte alignment through the ImageType 1 dictionary image operator path, independently of the Level 1 operand-form path.

## Changes

- Extended `TestImageDictionarySupportsTwelveBitSamples` with a DeviceGray 3×2 image.
- The dictionary's `DataSource` procedure returns each of the ten image bytes as an independent one-byte string.
- Each row contains three 12-bit samples (36 bits) and four padding bits in its fifth byte.
- Asserted all six grayscale pixels in row-major order.
- Production code is unchanged; this is a focused compatibility regression.

## Validation

- [ ] Run `go test ./vm -run '^TestImageDictionarySupportsTwelveBitSamples$' -count=1 -timeout=60s` locally.
- Do not mark this increment verified until the local result is recorded.

**Status: DICTIONARY CHUNKED ROW-ALIGNMENT REGRESSION ADDED / LOCAL VALIDATION PENDING.**
