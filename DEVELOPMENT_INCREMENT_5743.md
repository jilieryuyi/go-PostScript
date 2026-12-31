# Increment 5743: truncated five-colorant 12-bit DeviceN row across backends

## Finding

Increments 5741 and 5742 verify complete string-backed and one-byte-chunked five-colorant 12-bit rows. The related odd-component EOF integration regression covers only three colorants, leaving the complete five-colorant ImageType 1 path without a partial-final-row check.

## Change

- Add `TestRenderEPSCompleteDeviceNFiveColorant12BitTruncatedRowAcrossBackends` to the existing 12-bit odd-component EOF regression file.
- Provide one complete eight-byte row followed by only four bytes of the next eight-byte row, then EOF.
- Verify that the complete row remains intact and the incomplete row is discarded in PNG, SVG's embedded PNG, and the PDF DeviceRGB stream; verify JPEG output remains decodable at the expected dimensions.

## Validation

The latest root `debug.log` confirms Increment 5741 passed (`render 2.417s`) and Increment 5742 passed (`render 0.120s`), both exit 0.

**Status: TEST ADDED; INCREMENT 5743 LOCAL VALIDATION PENDING.**

**Focused command:**

```sh
go test ./render -run '^TestRenderEPSCompleteDeviceNFiveColorant12BitTruncatedRowAcrossBackends$' -count=1 -timeout=120s
```
