# Increment 5370 — chunked DeviceRGB dictionary rows at 12 bits per component

## Scope

Extend the dictionary-form ImageType 1 12-bit row-alignment coverage from DeviceGray to DeviceRGB, including procedure chunk boundaries.

## Changes

- Extended TestImageDictionarySupportsTwelveBitSamples with a 1×2 DeviceRGB image.
- The DataSource procedure returns ten packed image bytes as ten independent one-byte strings.
- Each row contains three 12-bit component samples (36 bits) followed by four row-padding bits.
- Asserted both RGB pixels exactly: (18, 171, 222) and (8, 69, 120).
- The first focused run exposed an incorrect expected blue value: the packed first-row third sample is `0xDEF`, which scales to 222, not 255. Corrected the test expectation; no production defect was indicated.
- Production code is unchanged; this is a focused compatibility regression.

## Validation

- [ ] Re-run go test ./vm -run '^TestImageDictionarySupportsTwelveBitSamples
- Do not mark this increment verified until the local result is recorded.

**Status: RGB CHUNKED ROW-ALIGNMENT REGRESSION ADDED / LOCAL VALIDATION PENDING.**
 -count=1 -timeout=60s locally after correcting the expected pixel.
- Do not mark this increment verified until the local result is recorded.

**Status: RGB CHUNKED ROW-ALIGNMENT REGRESSION ADDED / LOCAL VALIDATION PENDING.**
