# Development Increment 5709: Preserve cross-type paint sequence across reset

## Change

Added `TestDrawImageDataPartialDeviceNResetPreservesCrossTypeSequence` in `graphics/devicen_test.go`.

The test records a vector fill followed by a DeviceN image paint, resets paint snapshots, then records another DeviceN image and another vector fill. It verifies that the shared operation sequence:

- Orders the first vector paint before the first image paint.
- Continues increasing after `ResetPaintOperations`.
- Orders the post-reset vector paint after the post-reset image paint.

This protects consumers that merge the separately exposed vector and image operation snapshots into one original paint-order stream.

## Validation

Run the focused test locally:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNResetPreservesCrossTypeSequence$' -count=1 -timeout=60s
```

The test result is pending the next local test run; no passing result is claimed here.
