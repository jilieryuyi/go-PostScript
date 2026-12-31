# Increment 5740: complete packed DeviceN 12-bit row padding

## Finding

Partial ImageType 1 DeviceN coverage verifies that each odd-width five-colorant 12-bit row is independently byte-aligned. The complete packed DeviceN entry point lacked an equivalent multi-row regression.

## Change

- Add `TestDrawDeviceNImageBitsFiveColorant12BitRowsKeepPadding` to `graphics/devicen_test.go`.
- Exercise a two-row, one-pixel-wide image with five 12-bit colorants. Each row contains 60 sample bits and occupies eight bytes.
- Verify the second row begins after the first row's four padding bits, both TintTransform calls receive all five components, and the rendered pixels match the ImageOperation snapshot.
- No production code change; this covers the complete-image entry point's row stride behavior.

## Validation

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

**Focused command:**

```sh
go test ./graphics -run '^TestDrawDeviceNImageBitsFiveColorant12BitRowsKeepPadding$' -count=1 -timeout=120s
```
