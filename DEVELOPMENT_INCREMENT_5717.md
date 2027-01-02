# Development Increment 5717: Nil-State Snapshot Accessors

## Scope

Add a focused regression test for the four State snapshot accessors: `Path()`, `Operations()`, `TextOperations()`, and `ImageOperations()`.

## Expected behavior

Calling any accessor on a nil `*State` returns nil without panicking. Calling the same accessors on a valid, newly initialized State returns an empty, non-nil slice. This preserves the distinction between an absent receiver and an initialized receiver with no captured data.

## Validation

Run the focused test locally:

```bash
go test ./graphics -run '^TestDrawImageDataPartialDeviceNNilStateSnapshotAccessors$' -count=1 -timeout=60s
```

Validation is pending the user's local test run; this increment does not claim an unobserved test result.
