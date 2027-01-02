# Increment 6029 — Verify PDF soft-mask alpha sample round-trip

## Change

- Added `TestPDFVectorImageSoftMaskPreservesAlphaSamples` to the existing PDF image-sharing test file.
- The regression serializes a four-pixel RGB image with transparent, partially transparent, and opaque alpha samples, locates the page image XObject and its indirect `/SMask`, and decodes both Flate streams.
- It asserts exact RGB sample preservation and exact DeviceGray soft-mask sample preservation. This tests emitted pixel data, not just `/SMask` object wiring.

## Validation

Local execution is pending:

```sh
go test ./render -run '^TestPDFVectorImageSoftMaskPreservesAlphaSamples$' -count=1
```

The root `debug.log` available in the repository is an old Increment 6005 log, not evidence for this change.
