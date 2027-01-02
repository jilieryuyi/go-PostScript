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

- [x] Run `go test ./vm -run '^TestImageDictionarySupportsTwelveBitSamples
 -count=1 -timeout=60s` locally; passed in 0.339s (exit 0), recorded in root `debug.log` at commit `519c8ceeb68475169b7f1b077b0e45c9e5269c1d`.

**Status: VERIFIED BY LOCAL TESTS.**
