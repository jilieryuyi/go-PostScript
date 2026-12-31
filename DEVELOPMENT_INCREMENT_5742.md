# Increment 5742: chunked five-colorant 12-bit DeviceN rows across backends

## Finding

Increment 5741 covers complete string-backed five-colorant 12-bit rows, while the existing split-packed-sample integration test uses only two DeviceN colorants. A five-colorant procedure DataSource case is needed to exercise one-byte chunks that split both packed samples and the per-row four-bit padding boundary.

## Change

- Add `TestRenderEPSCompleteDeviceNFiveColorant12BitChunkedRowsAcrossBackends` to the existing consolidated local DeviceN stream test file.
- Deliver the 16-byte, two-row source one byte per DataSource call.
- Verify exact pixels in PNG and SVG's embedded PNG, JPEG dimensions/decodability, and the PDF DeviceRGB image stream.
- Keep the test-only change in the existing render test file.

## Validation

Increment 5741 is verified by the latest root `debug.log`: its complete string-backed five-colorant integration regression passed (`render 2.716s`, exit 0).

**Status: TEST ADDED; INCREMENT 5742 LOCAL VALIDATION PENDING.**

**Focused command:**

```sh
go test ./render -run '^TestRenderEPSCompleteDeviceNFiveColorant12BitChunkedRowsAcrossBackends$' -count=1 -timeout=120s
```
