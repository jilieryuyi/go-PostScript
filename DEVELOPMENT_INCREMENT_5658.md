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

The latest supplied root `debug.log` does not execute the Increment 5657 or 5658 focused commands; it only reruns Increment 5656's string and split-packed-sample tests. Their earlier successful local runs remain recorded above, but this log does not constitute a fresh verification of 5657/5658.

## Focused validation

```sh
go test ./render -run '^TestRenderEPSImageLocalDeviceNLowBitPartialRowEOFAcrossBackends$' -count=1 -timeout=120s
```

## Next

Next, rerun Increment 5657 and 5658 together to confirm non-byte-aligned row padding and partial-row EOF behavior against the current main branch.
