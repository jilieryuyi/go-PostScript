# Development Increment 5719: DeviceN Image Descriptor Snapshot

## Scope

Add a regression test for caller-owned DeviceN descriptor mutation during image decoding. The public partial-image entry point must snapshot the descriptor before invoking its tint transform.

## Expected behavior

The test's first tint-transform call mutates the original descriptor's colorant slice, alternate color space, and callback. The in-flight image must continue using the originally captured two-colorant RGB descriptor and original callback for subsequent pixels. Both decoded pixels and the recorded image-operation color-space metadata must reflect the captured descriptor.

## Validation

Run the focused test locally:

```bash
go test ./graphics -run '^TestDrawImageDataPartialDeviceNSnapshotsDescriptorBeforeTintTransform$' -count=1 -timeout=60s
```

Validation is pending the user's local test run; this increment does not claim an unobserved test result.
