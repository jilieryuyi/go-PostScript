# Increment 5630 — image interpolation across graphics-state restore

- Read the latest root `debug.log`: the combined translated/reflected/rotated CTM and two-axis interpolation graphics tests passed (2.887s, exit 0).
- The log does not include the Increment 5629 clip-path interpolation test, so that specific regression remains locally unverified.
- Added `TestDrawImageInterpolationTracksSavedAndRestoredGraphicsState` in `graphics/state_test.go`.
- The test saves graphics state, applies a clip, paints an interpolated image, restores the state, then paints a second interpolated image under a translated CTM.
- It verifies exact destination pixels, confirms the first image operation retains its paint-time clip snapshot, confirms the second does not inherit the restored clip, and checks that both operations retain `Interpolate=true`.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./graphics -run '^TestDrawImageInterpolation(HonorsClipPath|TracksSavedAndRestoredGraphicsState)$' -count=1`.
