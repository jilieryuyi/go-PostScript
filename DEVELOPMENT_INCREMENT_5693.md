# Increment 5693 — validate partial DeviceN image outputs across alternate spaces

## Change

Expanded the malformed TintTransform output regression to cover all supported DeviceN alternate spaces: Gray, RGB, and CMYK. The cases include wrong output component counts, non-finite values, and out-of-range components.

Each case verifies that the partial image operation fails with `ErrInvalidDeviceNTintTransform`, preserves the existing destination pixel, and does not append an image operation.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNInvalidTransformOutputIsAtomic$' -count=1 -timeout=60s
```

The latest supplied root `debug.log` ran only the earlier channel-count, five-colorant acceptance, and 12-bit row-padding tests. It did not execute the newer 5690–5692 regressions.
