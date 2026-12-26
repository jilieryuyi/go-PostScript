# Increment 4424 — enforce exact lengths for filtered PDF streams

- **Status:** PARTIAL; code committed, local Go tests unavailable.
- Root cause: `validateStreamLength` had a compatibility fallback for streams whose declared length included a trailing EOL before `endstream`. That fallback was applied to every stream, including Flate-compressed image and soft-mask streams. Consequently, an off-by-one Flate `/Length` could be accepted when the extra byte was the line ending.
- Fix: retain the legacy EOL-inclusive fallback only for streams without a `/Filter` entry. Filtered streams (including the FlateDecode RGB and soft-mask image streams) now require the exact declared payload length.
- Existing regression cases in `TestValidatePDFResourceObjectTypes` and `TestValidatePDFResourceObjectTypesReportsSoftMaskDiagnostics` exercise the mismatched soft-mask length and its diagnostic path. No production validation was relaxed.
- **Verification:** Not run. A fresh clone attempt failed because this environment cannot resolve github.com. The two focused tests and full suite remain unverified.
- **Next:** Run `go test ./render -run 'TestValidatePDFResourceObjectTypes' -count=1`, then `go test ./... -json -timeout=300s`. If the raster-page content stream compatibility case regresses, isolate its EOL-inclusive encoding to unfiltered content streams rather than weakening filtered-image validation.
