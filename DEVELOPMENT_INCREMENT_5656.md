# Increment 5656 — image-local low-bit DeviceN string DataSource

## Scope

- `TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends` exercises image-local DeviceN color spaces using direct string DataSources.
- Covers packed 1-, 2-, 4-, 8-, and 12-bit samples.
- Uses a non-default Decode interval for the second tint component.
- Checks PNG and SVG embedded PNG pixels, JPEG output, and PDF DeviceRGB image samples.

## Latest log review

The latest root `debug.log` does not contain the Increment 5656 focused test command. It only records successful reruns of Increment 5657 and 5658. Increment 5656 therefore remains locally unverified.

The 12-bit direct-string case has been added to the test matrix and needs the focused run below.

## Focused validation

```sh
go test ./render -run '^TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends$' -count=1 -timeout=120s
```

## Next

After this test passes, extend the procedure DataSource coverage to chunk boundaries that split packed samples and cross scanline transitions.
