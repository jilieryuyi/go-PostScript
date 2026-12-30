# Increment 5656 — image-local low-bit DeviceN string DataSource

## Scope

- `TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends` exercises image-local DeviceN color spaces using direct string DataSources.
- Covers packed 1-, 2-, 4-, 8-, and 12-bit samples.
- Uses a non-default Decode interval for the second tint component.
- Checks PNG and SVG embedded PNG pixels, JPEG output, and PDF DeviceRGB image samples.

## Latest log review

The latest root `debug.log` still does not contain the Increment 5656 focused test command. It records successful reruns of Increment 5657 (`2.194s`) and 5658 (`0.185s`), both exit 0. Increment 5656 therefore remains locally unverified.

The 12-bit direct-string case has been added to the test matrix and needs the focused run below.

## Focused validation

```sh
go test ./render -run '^TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends$' -count=1 -timeout=120s
```

## Next

The split-chunk Procedure DataSource regression is now tracked by `TestRenderEPSImageLocalDeviceNSplitPackedSamplesAcrossBackends` in `render/devicen_image_local_lowbit_stream_test.go`; validate it after the direct-string test.
