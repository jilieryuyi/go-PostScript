# Development Increment 5727: Preserve Repeated DeviceN /None Image Channels

## Validation reviewed

The latest root `debug.log` confirms Increment 5726's focused maximum-valid/over-limit boundary tests passed (`graphics 3.195s`, exit 0).

## Change

Added `TestDrawImageDataPartialDeviceNRepeatedNoneColorantsPreserveImageTintPositions`. The 16-channel image contains repeated `None` colorants at three non-adjacent positions. The regression verifies that:

- Every declared sample is delivered to TintTransform in its original position, including the `None` entries.
- Repeated `None` names do not cause valid descriptors to be rejected or compacted.
- The transform's output uses the expected original positions and produces the expected pixel.
- Exactly one image operation is recorded.

This complements the 16-colorant maximum and 17-colorant rejection boundary coverage.

## Validation

The regression is committed but has not yet been run locally.

**Next focused command:**

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNRepeatedNoneColorantsPreserveImageTintPositions$' -count=1 -timeout=120s
```
