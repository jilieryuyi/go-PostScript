# Development Increment 5726: Reject DeviceN Image Descriptors Above the Colorant Limit

## Validation reviewed

The latest root `debug.log` confirms `TestDrawImageDataPartialDeviceNDecodesAllSixteenColorantsInOrder` passed locally at all supported sample depths (graphics 3.204s, exit 0).

## Change

Added `TestDrawImageDataPartialDeviceNRejectsSeventeenColorantsBeforeEOF`. It exercises the first invalid descriptor size immediately above the supported 16-colorant limit, with an empty image source. The test verifies:

- The call returns `ErrInvalidDeviceNColorants` rather than treating EOF as the primary error.
- The TintTransform is never executed.
- No image operation is recorded and the destination pixel remains untouched.

Together with Increment 5725, this establishes both sides of the descriptor-size boundary.

## Validation

The new regression is committed but has not yet been run locally.

**Next focused command:**

```sh
go test ./graphics -run '^(TestDrawImageDataPartialDeviceNDecodesAllSixteenColorantsInOrder|TestDrawImageDataPartialDeviceNRejectsSeventeenColorantsBeforeEOF)$' -count=1 -timeout=120s
```
