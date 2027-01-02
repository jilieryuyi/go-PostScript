# Increment 5623 — procedure-backed ImageType 1 interpolation

- The latest root `debug.log` records a successful pull through Increment 5622 and the Increment 5621 render integration test (3.450s, exit 0). It does not contain the focused `graphics` package command for the new interpolation edge unit test, so that unit test remains locally unverified.
- Added `TestImageDictionaryProcedureInterpolateChangesRasterSamples` in `vm/graphics_operator_test.go`.
- The new VM-level test exercises a procedure-backed DeviceGray ImageType 1 source at 2×1 scaled to 4×1, comparing exact nearest-neighbor samples `[0, 0, 255, 255]` with bilinear samples `[0, 64, 191, 255]`. It also checks the recorded image operation's interpolation hint.
- This complements the EPS string-source integration test by validating the deferred procedure DataSource execution path.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./vm -run '^TestImageDictionaryProcedureInterpolateChangesRasterSamples$' -count=1`.
