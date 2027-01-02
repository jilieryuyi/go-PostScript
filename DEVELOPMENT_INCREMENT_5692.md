# Increment 5692 — reject invalid DeviceN image transform output atomically

## Change

Added table-driven partial ImageType 1 regressions for malformed TintTransform results: wrong alternate component count, NaN, positive infinity, a component below zero, and a component above one.

Every case starts with a nontransparent destination pixel and verifies the invalid transform result returns `ErrInvalidDeviceNTintTransform`, leaves the destination unchanged, and does not append an image operation.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^(TestDrawImageDataPartialDeviceNInvalidTransformOutputIsAtomic|TestDrawImageDataPartialDeviceNTransformErrorIsAtomic)$' -count=1 -timeout=60s
```

The latest supplied root `debug.log` reports the older channel-count/positive five-colorant/12-bit row command passed (`graphics 2.817s`, exit 0). It did not execute the Increment 5690 or 5691 tests.
