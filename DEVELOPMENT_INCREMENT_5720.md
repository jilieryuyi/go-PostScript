# Development Increment 5720: DeviceN Image Input Slice Isolation

## Scope

Snapshot the partial DeviceN image's source byte slice and Decode array before invoking the caller-provided tint transform.

## Behavior

TintTransform is caller code and may close over the original input slices. Without defensive copies, it could mutate bytes or Decode endpoints that have not yet been consumed, making later pixels depend on callback side effects. The DeviceN entry point now copies both slices before decoding begins.

The regression test mutates the second pixel's source bytes and Decode pair during the first pixel's transform call, then verifies the second pixel still reflects the original image inputs.

## Validation

Run the focused test locally:

```bash
go test ./graphics -run '^TestDrawImageDataPartialDeviceNSnapshotsInputSlicesBeforeTintTransform$' -count=1 -timeout=60s
```

Validation is pending the user's local test run; this increment does not claim an unobserved test result.
