# Increment 5656 — image-local low-bit DeviceN string DataSource

## Scope

- `TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends` exercises image-local DeviceN color spaces using direct string DataSources.
- Covers packed 1-, 2-, 4-, 8-, and 12-bit samples.
- Uses a non-default Decode interval for the second tint component.
- Checks PNG and SVG embedded PNG pixels, JPEG output, and PDF DeviceRGB image samples.

## Latest log review

The latest root `debug.log` records the combined focused run after the dictionary-capacity fix. The latest supplied root `debug.log` confirms both `TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends` and `TestRenderEPSImageLocalDeviceNSplitPackedSamplesAcrossBackends` passed again: `ok github.com/jilieryuyi/go-PostScript/render 3.774s` (exit 0). The prior `4 dict` fixture failure is resolved by increasing the image dictionary capacity to `12 dict` in commit `d42297b`.

The 12-bit direct-string case has been added to the test matrix. The split-chunk test covers 1-, 2-, 4-, 8-, and 12-bit streams, with one-byte procedure chunks.

## Focused validation

```sh
go test ./render -run '^(TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends|TestRenderEPSImageLocalDeviceNSplitPackedSamplesAcrossBackends)

## Next

Extend image-local DeviceN Procedure DataSource coverage to malformed packed rows and verify deterministic handling of incomplete sample data across the PNG, JPEG, SVG, and PDF backends.
 -count=1 -timeout=120s
```

## Next

Extend image-local DeviceN Procedure DataSource coverage to malformed packed rows and verify deterministic handling of incomplete sample data across the PNG, JPEG, SVG, and PDF backends.
