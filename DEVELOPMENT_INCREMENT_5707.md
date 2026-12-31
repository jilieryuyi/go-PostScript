# Development Increment 5707: DeviceN image reset and HasImages lifecycle

## Change

Added `TestDrawImageDataPartialDeviceNResetPaintOperationsUpdatesHasImages` in `graphics/devicen_test.go`.

The test verifies that:

- A nil graphics state safely reports no raster images and accepts a paint-operation reset.
- A newly created state reports no raster image before painting.
- A DeviceN image paint makes `HasImages` true.
- `ResetPaintOperations` clears the retained image-operation snapshots and makes `HasImages` false.
- A subsequent DeviceN image paint makes `HasImages` true again.

This pins the public query to the currently retained image-operation collection and protects the reset/reuse lifecycle.

## Validation

Run the focused test locally:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNResetPaintOperationsUpdatesHasImages$' -count=1 -timeout=60s
```

The test result is pending the next local test run; no passing result is claimed here.
