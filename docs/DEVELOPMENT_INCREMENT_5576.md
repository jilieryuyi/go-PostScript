# Development Increment 5576

## Explicit DeviceN ImageType 1 color-space capture

Inspected the ImageType 1 dictionary path for active and explicitly selected DeviceN color spaces. The implementation obtains the active DeviceN descriptor before scheduling a procedure-backed data source and stores that descriptor in the image continuation. This is important because the data-source procedure executes later and may itself change the current graphics color space.

Extended `TestImageDictionaryUsesActiveDeviceNColorSpace` so the deferred four-component DeviceN procedure case explicitly sets `/ColorSpace /DeviceN`, then changes the current color space to DeviceGray before returning its bytes. The expected result remains the DeviceN TintTransform's RGB alternate result, not a grayscale interpretation of the source bytes.

This increment adds regression coverage only. It does not change production behavior. The focused DeviceN validation-order and image tests remain pending local execution.

Validation command:

```bash
go test ./vm -run '^(TestSetColorSpaceDeviceNValidationPrecedesGraphicsStateLookup|TestImageDictionaryUsesActiveDeviceNColorSpace|TestImageDictionarySupportsTwelveBitSamples)$' -count=1 -timeout=120s
```
