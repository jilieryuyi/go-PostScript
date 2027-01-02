# Development Increment 5713: Verify complete text-operation snapshot isolation

## Change

Strengthened `TestDrawImageDataPartialDeviceNTextOperationSnapshotsAreDeepCopies` in `graphics/devicen_test.go`.

In addition to mutating the returned clip path, the test now mutates the returned text, encoding entry, origin, matrix, color, and encoding flag. A fresh `TextOperations` read must retain every original value. This checks that callers cannot alter either the nested clipping geometry or the value-bearing metadata in the state's recorded text operation.

## Validation

Run the focused test locally:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNTextOperationSnapshotsAreDeepCopies$' -count=1 -timeout=60s
```

The strengthened test result is pending the next local test run; no passing result is claimed here.
