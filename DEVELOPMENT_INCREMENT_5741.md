# Increment 5741: complete five-colorant 12-bit DeviceN backend parity

## Finding

The complete packed DeviceN graphics entry point now has a direct five-colorant, two-row 12-bit row-padding regression. Existing cross-backend odd-component coverage exercises procedure-backed partial data with three colorants, leaving a useful integration gap for complete string-backed input with five components.

## Change

- Add `TestRenderEPSCompleteDeviceNFiveColorant12BitRowsAcrossBackends` to the existing consolidated render regression file.
- Use a complete string-backed EPS ImageType 1 image with five 12-bit colorants. Each row contains 60 meaningful bits and four padding bits.
- Verify exact converted rows in PNG and SVG's embedded PNG, JPEG decodability and dimensions, and the PDF DeviceRGB image stream.
- Keep the regression in the existing render test file rather than creating a one-test file.

## Validation

The root `debug.log` currently confirms Increment 5740's graphics-layer row-padding test passed. It does not contain a result for this new cross-backend test.

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

**Focused command:**

```sh
go test ./render -run '^TestRenderEPSCompleteDeviceNFiveColorant12BitRowsAcrossBackends$' -count=1 -timeout=120s
```

## Follow-up: fixture syntax repair

The supplied root `debug.log` showed the focused Render test failed at compile time because the EPS raw-string `[]byte` declaration was missing its closing `)`. The fixture declaration has been corrected in a follow-up commit. This is a test-source syntax repair only; the cross-backend behavior remains unverified until the focused test is rerun.

**Next command:** `go test ./render -run '^TestRenderEPSCompleteDeviceNFiveColorant12BitRowsAcrossBackends$' -count=1 -timeout=120s`.

## Follow-up: use only supported TintTransform operators

The latest root `debug.log` shows the corrected fixture compiles, but its TintTransform failed because `array` is not in the VM's intentionally restricted numeric TintTransform subset. Replaced the array-building expression with stack-only `exch`/`pop` operations followed by the supported arithmetic expression. The intended mapping (fifth tint to red, its complement to green, blue zero) is retained.

The corrected cross-backend regression subsequently passed locally (`render 2.716s`, exit 0), as recorded in the root `debug.log`.

**Next command:** `go test ./render -run '^TestRenderEPSCompleteDeviceNFiveColorant12BitRowsAcrossBackends$' -count=1 -timeout=120s`.
