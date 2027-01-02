# Increment 5695 — partial DeviceN Gray and CMYK alternate images

## Change

Added `TestDrawImageDataPartialDeviceNGrayAndCMYKAlternatesKeepPartialRows`. It exercises successful Gray and CMYK alternate conversions for five-colorant DeviceN image data where the first row is complete and the following row is truncated.

The test checks the converted pixel values, confirms the tint transform is called only for the complete row, verifies the truncated row remains transparent in both the destination and operation snapshot, and confirms converted DeviceN snapshots are recorded as RGB.

## Validation

Pending local execution:

```sh
go test ./graphics -run '^TestDrawImageDataPartialDeviceNGrayAndCMYKAlternatesKeepPartialRows$' -count=1 -timeout=60s
```

Latest supplied `debug.log` confirms Increment 5694's callback-failure atomicity test passed (`graphics 3.038s`, exit 0). The log did not run the Increment 5693 invalid-output matrix or the earlier EOF regression.
