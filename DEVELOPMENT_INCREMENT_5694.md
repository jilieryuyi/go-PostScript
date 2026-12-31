# Increment 5694 — cover DeviceN callback failures across alternates

## Change

Expanded `TestDrawImageDataPartialDeviceNTransformErrorIsAtomic` into Gray, RGB, and CMYK subtests. Each transform succeeds for the first pixel and returns a sentinel error for the second pixel.

The regression verifies error identity through wrapping, exactly two transform calls, unchanged destination pixels, and no partially recorded image operation for each alternate space.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNTransformErrorIsAtomic$' -count=1 -timeout=60s
```

The latest supplied root `debug.log` ran only the earlier three DeviceN channel-count and 12-bit row-padding tests. It did not execute the Increment 5693 alternate-output test or the newer EOF/callback-failure regressions.
