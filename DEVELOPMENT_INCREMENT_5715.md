# Development Increment 5715: Verify current-path snapshot isolation

## Change

Added `TestDrawImageDataPartialDeviceNPathSnapshotIsDeepCopy` to `graphics/devicen_test.go`.

The test builds a closed path containing a cubic curve, mutates the returned `Path()` snapshot's flattened points, cubic control/end points, close-segment endpoint, and closed flag, then reads the path and current point again. The State-owned path must remain unchanged.

## Validation

Run the focused test locally:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNPathSnapshotIsDeepCopy$' -count=1 -timeout=60s
```

The result is pending the next local test run; no passing result is claimed here.
