# Increment 6028 — Verify SVG embedded PNG alpha preservation

## Change

- Added `TestSVGPNGDataURIWriterPreservesAlphaSamples` to the existing render test file.
- The regression sends fully transparent, partially transparent, and opaque NRGBA samples through the actual SVG PNG data-URI writer, decodes the emitted PNG, and checks dimensions, alpha values, and visible RGB channels.
- This closes a narrow unit-test gap between the existing real-EPS SVG image payload checks and the PDF soft-mask sharing/validation regressions. No production serialization behavior was changed.

## Validation

Local execution is pending:

```sh
go test ./render -run '^TestSVGPNGDataURIWriterPreservesAlphaSamples$' -count=1
```

The root `debug.log` available in the repository is an old Increment 6005 log, not evidence for this change.
