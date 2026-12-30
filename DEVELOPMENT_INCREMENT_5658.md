# Increment 5658 — image-local low-bit DeviceN partial-row EOF

## Status

- Added `TestRenderEPSImageLocalDeviceNLowBitPartialRowEOFAcrossBackends`.
- Covers 1-, 2-, 4-, 8-, and 12-bit image-local DeviceN procedure DataSources.
- Each case supplies two complete scanlines followed by one byte of an incomplete third scanline.
- Verifies complete rows remain opaque and the incomplete row remains transparent in PNG and SVG-embedded PNG.
- Checks JPEG white compositing and PDF DeviceRGB samples plus soft-mask alpha counts.
- Local validation: PASS. The latest root `debug.log` records the focused test completing successfully (`0.150s`, exit 0).

## Prior increment review

The latest root `debug.log` confirms Increment 5657 passed again (`2.130s`, exit 0). Increment 5656's direct-string low-bit test is still absent from the supplied log and remains unverified.

## Latest log review

The newest root `debug.log` records both Increment 5657 (`2.130s`, exit 0) and Increment 5658 (`0.150s`, exit 0). The 5658 matrix includes 1-, 2-, 4-, 8-, and 12-bit packed samples.

## Focused validation

```sh
go test ./render -run '^TestRenderEPSImageLocalDeviceNLowBitPartialRowEOFAcrossBackends$' -count=1 -timeout=120s
```

## Next

Next, run the still-pending Increment 5656 direct-string test, then extend coverage to low-bit DeviceN chunk splits inside packed samples and row transitions.
