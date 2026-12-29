# Increment 5370 — chunked DeviceRGB dictionary rows at 12 bits per component

## Scope

Extend the dictionary-form ImageType 1 12-bit row-alignment coverage from DeviceGray to DeviceRGB, including procedure chunk boundaries.

## Changes

- Extended TestImageDictionarySupportsTwelveBitSamples with a 1×2 DeviceRGB image.
- The DataSource procedure returns ten packed image bytes as ten independent one-byte strings.
- Each row contains three 12-bit component samples (36 bits) followed by four row-padding bits.
- Asserted both RGB pixels exactly: (18, 171, 255) and (8, 69, 120).
- Production code is unchanged; this is a focused compatibility regression.

## Validation

- [ ] Run go test ./vm -run '^TestImageDictionarySupportsTwelveBitSamples$' -count=1 -timeout=60s locally.
- Do not mark this increment verified until the local result is recorded.

**Status: RGB CHUNKED ROW-ALIGNMENT REGRESSION ADDED / LOCAL VALIDATION PENDING.**
