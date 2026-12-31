# Development Increment 5708: Reset vector and image paint snapshots together

## Change

Added `TestDrawImageDataPartialDeviceNResetPaintOperationsClearsVectorSnapshots` in `graphics/devicen_test.go`.

The test records a vector fill and a DeviceN image paint, then leaves a new two-point path unfinished before calling `ResetPaintOperations`. It verifies that:

- Both vector `Operations` and `ImageOperations` snapshots are cleared.
- The in-progress current path remains intact, including its points.
- Resetting page paint history does not act like `newpath` or discard unrelated graphics construction state.

## Validation

Run the focused test locally:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNResetPaintOperationsClearsVectorSnapshots$' -count=1 -timeout=60s
```

The test result is pending the next local test run; no passing result is claimed here.
