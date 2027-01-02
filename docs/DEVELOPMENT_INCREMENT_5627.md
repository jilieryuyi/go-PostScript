# Increment 5627 — interpolation with a rotated CTM

- The latest root `debug.log` confirms the EPS ImageType 1 interpolation integration test passed (6.975s) and the VM string/procedure/default interpolation tests passed (0.048s), both with exit code 0.
- The log does not include the Increment 5626 graphics CTM test command, so the translated/reflected graphics regressions remain locally unverified.
- Added `TestDrawImageInterpolationRespectsRotatedCTM` in `graphics/state_test.go`.
- The test rotates the image by 90 degrees, translates it into the surface, verifies the exact 2×2 grayscale sample orientation after inverse-transform lookup, and checks the image-operation interpolation flag.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./graphics -run '^TestDrawImageInterpolationRespects(Rotated|Reflected|Translated)CTM$' -count=1`.
