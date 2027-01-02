# Development Increment 5579

## Explicit DeviceN 12-bit string-source coverage

The latest root `debug.log` shows that the requested DeviceN validation-order, active-DeviceN image, and 12-bit image tests now pass together (`vm 1.566s`, exit 0). The log followed a successful pull of Increment 5578.

Extended `TestImageDictionaryUsesActiveDeviceNColorSpace` with an explicit `/ColorSpace /DeviceN` image using a direct string DataSource and 12-bit samples. The packed two-component sample is decoded immediately and its expected RGB result is asserted. This complements the explicit 8-bit string-source and Decode cases, plus existing procedure-source 12-bit premature-EOF coverage.

Test-only change. The new case awaits local execution.

Validation command:

```bash
go test ./vm -run '^(TestSetColorSpaceDeviceNValidationPrecedesGraphicsStateLookup|TestImageDictionaryUsesActiveDeviceNColorSpace|TestImageDictionarySupportsTwelveBitSamples)$' -count=1 -timeout=120s
```
