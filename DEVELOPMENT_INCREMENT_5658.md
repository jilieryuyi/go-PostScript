# Increment 5658 — image-local low-bit DeviceN partial-row EOF

## Status

- Added `TestRenderEPSImageLocalDeviceNLowBitPartialRowEOFAcrossBackends`.
- Covers 1-, 2-, 4-, 8-, and 12-bit image-local DeviceN procedure DataSources.
- Each case supplies two complete scanlines followed by one byte of an incomplete third scanline.
- Verifies complete rows remain opaque and the incomplete row remains transparent in PNG and SVG-embedded PNG.
- Checks JPEG white compositing and PDF DeviceRGB samples plus soft-mask alpha counts.
- Local validation is pending.

## Prior increment review

The latest root `debug.log` again confirms Increment 5657 passed:

```
ok  	github.com/jilieryuyi/go-PostScript/render	2.173s
===== exit 0 =====
```

Increment 5656's direct-string low-bit test is still absent from the supplied log and remains unverified.

## Latest log review

The newest root `debug.log` contains only the Increment 5657 command and its successful rerun (`2.173s`, exit 0). It does not contain the Increment 5658 command; Increment 5658 remains pending and must be run explicitly. The test matrix has since been extended to include 12-bit packed samples.

## Focused validation

```sh
go test ./render -run '^TestRenderEPSImageLocalDeviceNLowBitPartialRowEOFAcrossBackends$' -count=1 -timeout=120s
```

## Next

After the partial-row EOF regression is verified, run the still-pending Increment 5656 direct-string test, then extend coverage to low-bit DeviceN chunk splits inside packed samples and row transitions.
