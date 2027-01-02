# Development Increment 5714: Verify vector-operation snapshot isolation

## Change

Added `TestDrawImageDataPartialDeviceNVectorOperationSnapshotsAreDeepCopies` to `graphics/devicen_test.go`.

The test records a clipped cubic stroke with a non-empty dash pattern, mutates the returned operation's flattened path points, native cubic segment control/end points, dash array, and nested clip geometry, then fetches the operation again and verifies that the State-owned snapshot is unchanged. This exercises each slice-backed component cloned by `State.Operations`.

## Validation

Run the focused test locally:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNVectorOperationSnapshotsAreDeepCopies$' -count=1 -timeout=60s
```

The result is pending the next local test run; no passing result is claimed here.
