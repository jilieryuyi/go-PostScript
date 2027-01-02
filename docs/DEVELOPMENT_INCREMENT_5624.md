# Increment 5624 — ImageType 1 interpolation default

- The latest root `debug.log` shows the EPS interpolation integration test passed again (0.115s, exit 0), but it does not show the requested VM-level procedure DataSource test. The VM test therefore remains unverified locally.
- Extended `TestImageDictionaryPreservesInterpolateForStringAndProcedureSources` with an ImageType 1 dictionary that omits `/Interpolate`.
- The case verifies the PostScript default is false and that the recorded image operation retains that default for a string DataSource.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./vm -run '^(TestImageDictionaryPreservesInterpolateForStringAndProcedureSources|TestImageDictionaryProcedureInterpolateChangesRasterSamples)$' -count=1`.
