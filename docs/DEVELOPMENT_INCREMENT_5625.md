# Increment 5625 — interpolation with a translated CTM

- The latest root `debug.log` confirms both previous focused validations passed: the EPS ImageType 1 interpolation integration test (0.105s) and the VM string/procedure/default interpolation tests (1.340s), each with exit code 0.
- Added `TestDrawImageInterpolationRespectsTranslatedCTM` in `graphics/state_test.go`.
- The regression applies a non-identity translated CTM, draws a two-sample grayscale image with interpolation enabled, checks the exact bilinear samples at the translated device coordinates, and verifies pixels immediately outside the translated image remain transparent.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./graphics -run '^TestDrawImageInterpolationRespectsTranslatedCTM$' -count=1`.
