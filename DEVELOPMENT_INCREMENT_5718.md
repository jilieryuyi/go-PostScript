# Development Increment 5718: Excess Partial DeviceN Image Data

## Scope

Add a focused regression test for the upper boundary of partial DeviceN image input. A partial image source may end before the declared image extent, but it must not provide bytes beyond that extent.

## Expected behavior

For a 1x1 image with five 8-bit DeviceN components, exactly five bytes are valid. Supplying a sixth byte returns `ErrInvalidImageData` before the tint transform is invoked. The existing surface pixel remains unchanged and no image-operation snapshot is recorded.

## Validation

Run the focused test locally:

```bash
go test ./graphics -run '^TestDrawImageDataPartialDeviceNRejectsExcessDataAtomically$' -count=1 -timeout=60s
```

Validation is pending the user's local test run; this increment does not claim an unobserved test result.
