# Increment 4423 — isolate PDF soft-mask stream mutation

- **Status:** PARTIAL; tests have not been executed locally.
- Tightened `TestValidatePDFResourceObjectTypesReportsSoftMaskDiagnostics`: the invalid stream-length mutation is now scoped to object 8 by locating its object header and terminator, then replacing the expected compressed alpha-stream fixture only inside that object. This avoids accidentally depending on a matching byte sequence elsewhere in the PDF.
- The mutation verifies that object 8 contains the expected serialized compressed stream before changing its declared length. The production validator is unchanged.
- The main-branch `TestValidatePDFResourceObjectTypes` source already computes the RGB image `/Length` from `len(rgbSamples)`; there is no hard-coded `/Length 14` in the current source. The reported failure line therefore does not match the current main-branch source revision, or the test binary was built from an older checkout. Verify the checked-out commit and inspect the current test source before diagnosing this as a remaining production defect.
- **Verification:** Not run; local environment cannot resolve github.com. Neither reported failure is claimed fixed until focused and full test runs pass.
- **Next:** Confirm the test runner is on current `main` (expected revision includes the dynamic RGB length calculation), run the two focused tests, then the full `go test ./... -json -timeout=300s` suite. If object 7 still fails on the current revision, inspect its object slice and computed length at the failing call site rather than hard-coding a replacement length.

