# Development Increment 5575 — DeviceN setcolorspace validation order

## Verified input

The latest user-provided root `debug.log` confirms all three Increment 5574 focused VM tests pass (`vm 0.064s`, exit 0).

## Inspection and change

The DeviceN branch of `operatorSetColorSpace` validates colorant structure and names, alternate-space support, and restricted TintTransform procedure contents before requesting the active graphics state. It also delays popping the operand until the color space has been installed successfully.

Added `TestSetColorSpaceDeviceNValidationPrecedesGraphicsStateLookup` with three malformed DeviceN arrays in a context that deliberately has no graphics state. It checks that:
- a non-name colorant reports `ErrTypeCheck`;
- an unsupported alternate space reports `ErrRangeCheck` before inspecting the invalid tint procedure;
- an unsupported TintTransform operator reports `ErrUndefinedName`;
- each error leaves the original DeviceN array on the operand stack.

No production-code behavior was changed because inspection found the validation ordering already implemented as intended. The new regression tests need a local run.

## Next validation

```sh
go test ./vm -run '^(TestSetColorSpaceDeviceNValidationPrecedesGraphicsStateLookup|TestImageDictionaryUsesActiveDeviceNColorSpace|TestImageDictionarySupportsTwelveBitSamples)$' -count=1 -timeout=120s
```

This command covers the new validation-order assertions and existing DeviceN image setup/12-bit sample behavior. It is not a full-suite test.
