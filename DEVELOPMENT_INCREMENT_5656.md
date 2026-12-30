# Increment 5656 — image-local low-bit DeviceN string DataSource

## Scope

- `TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends` exercises image-local DeviceN color spaces using direct string DataSources.
- Covers packed 1-, 2-, 4-, 8-, and 12-bit samples.
- Uses a non-default Decode interval for the second tint component.
- Checks PNG and SVG embedded PNG pixels, JPEG output, and PDF DeviceRGB image samples.

## Latest log review

The latest root `debug.log` records the combined focused run. The split-chunk test did not report a failure, but the direct-string test failed for every bit depth because its PostScript image dictionary was declared as `4 dict` while it stores eight entries (`ImageType`, `Width`, `Height`, `BitsPerComponent`, `ImageMatrix`, `ColorSpace`, `Decode`, `DataSource`). Increased its capacity to `12 dict` in commit `d42297b`. Both focused tests must be rerun before being marked verified.

The 12-bit direct-string case has been added to the test matrix. The split-chunk test covers 1-, 2-, 4-, 8-, and 12-bit streams, with one-byte procedure chunks.

## Focused validation

```sh
go test ./render -run '^(TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends|TestRenderEPSImageLocalDeviceNSplitPackedSamplesAcrossBackends)
```

## Next

The split-chunk Procedure DataSource regression is now tracked by `TestRenderEPSImageLocalDeviceNSplitPackedSamplesAcrossBackends` in `render/devicen_image_local_lowbit_stream_test.go`; validate it together with the direct-string regression using the focused command above.
 -count=1 -timeout=120s
```

## Next

The split-chunk Procedure DataSource regression is now tracked by `TestRenderEPSImageLocalDeviceNSplitPackedSamplesAcrossBackends` in `render/devicen_image_local_lowbit_stream_test.go`; validate it after the direct-string test.
