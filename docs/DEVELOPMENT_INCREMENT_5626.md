# Increment 5626 — interpolation with a reflected CTM

- The latest root `debug.log` confirms the previous EPS integration test passed (0.109s) and the VM interpolation/default tests passed (0.053s), both with exit code 0.
- The log does not contain the Increment 5625 translated-CTM graphics test command, so that test remains locally unverified.
- Added `TestDrawImageInterpolationRespectsReflectedCTM` in `graphics/state_test.go`.
- The regression reflects the user-space x axis and translates the image into the target surface, then checks the exact reversed bilinear sequence `[255, 191, 64, 0]` and verifies the adjacent outside pixel remains transparent.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./graphics -run '^TestDrawImageInterpolationRespects(Translated|Reflected)CTM$' -count=1`.
