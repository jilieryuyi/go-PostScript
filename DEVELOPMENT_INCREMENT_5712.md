# Development Increment 5712: Deep-copy text operation clipping snapshots

## Change

Added `TestDrawImageDataPartialDeviceNTextOperationSnapshotsAreDeepCopies` in `graphics/devicen_test.go`.

The test records text while a rectangular clip is active, mutates a point in the clip geometry returned by `TextOperations`, and reads the snapshots again. It verifies the stored text operation retains the original clip point, protecting the recorded paint history from caller mutation.

This complements the existing deep-copy checks for vector and DeviceN image operation snapshots.

## Validation

Run the focused test locally:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNTextOperationSnapshotsAreDeepCopies$' -count=1 -timeout=60s
```

The test result is pending the next local test run; no passing result is claimed here.
