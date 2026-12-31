# Increment 5748: custom Decode on padded multi-pixel DeviceN rows

## Finding

The render-level DeviceN matrix exercises custom Decode intervals, and Increment 5747 exercises multi-pixel row padding through the graphics ImageBits API. Their combination was not directly covered at that API boundary.

## Change

- Add `TestDrawDeviceNImageBitsFiveColorant12BitMultiPixelRowsApplyDecode` to `graphics/devicen_test.go`.
- Use a three-pixel-wide, two-row, five-colorant 12-bit image with independently padded 23-byte rows.
- Apply a non-default Decode interval of 0.25–0.75 to the fifth colorant and verify the resulting alternating RGB pixels.
- Verify one TintTransform call per source pixel and exact pixels in both the rendered Surface and ImageOperation snapshot.
- No production code change; this increment adds focused regression coverage.

## Validation

**Status: FOCUSED GRAPHICS TEST PASSED; RENDER PACKAGE TEST FAILED.**

The focused Graphics test was run from the repository root and passed:

```sh
go test ./graphics -run '^TestDrawDeviceNImageBitsFiveColorant12BitMultiPixelRowsApplyDecode$' -count=1 -timeout=120s
```

The same validation batch ran `go test ./render -timeout=60s`, which exited with status 1. Failures include DeviceN chunked/padded and truncated image rows, packed DeviceN truncation, ImageType 1 interpolation, PDF DeviceN resource validation, PDF image/font resource reuse, and image matrix/clip preservation. These failures are not evidence against the focused Graphics test, but they leave the broader Render regression suite failing and require separate fixes.
