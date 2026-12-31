# Development Increment 5711: Preserve unified text/vector/image paint order

## Change

Added `TestDrawImageDataPartialDeviceNResetPreservesTextVectorImageSequence` in `graphics/devicen_test.go`.

The test records a text paint, vector fill, and DeviceN image in that order and verifies their separately exposed snapshots retain strictly increasing shared sequence numbers. It then resets paint snapshots, repeats all three paint types, and verifies the order remains intact and the sequence continues beyond the pre-reset image paint.

This extends the cross-type ordering regression coverage to text operations, not just vector and image operations.

## Validation

Run the focused test locally:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNResetPreservesTextVectorImageSequence$' -count=1 -timeout=60s
```

The test result is pending the next local test run; no passing result is claimed here.
