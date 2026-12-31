# Development Increment 5716: DeviceN Image Snapshot Metadata Isolation

## Scope

Strengthen the existing image-operation snapshot regression test in `graphics/devicen_test.go`. The test already mutates returned pixel bytes and nested clip geometry; it now also mutates the returned `image.RGBA` stride and rectangle and the image-operation color-space, interpolation, and matrix metadata.

## Expected behavior

A caller mutating any field of an `ImageOperations()` result must not alter the State-owned image snapshot. A subsequent call must retain the original pixel sample, RGBA layout metadata, image metadata, and clip geometry.

## Validation

Run the focused test locally:

```bash
go test ./graphics -run '^TestDrawImageDataPartialDeviceNImageOperationSnapshotsAreDeepCopies$' -count=1 -timeout=60s
```

Validation is pending the user's local test run; this increment does not claim an unobserved test result.
