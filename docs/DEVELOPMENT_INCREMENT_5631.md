# Increment 5631 — nested clip restoration for interpolated images

- Read the latest root `debug.log`: the translated/reflected/rotated CTM and two-axis interpolation graphics tests passed (2.955s, exit 0).
- The log does not contain the Increment 5630 clip-path and save/restore tests; those remain locally unverified.
- Added `TestDrawImageInterpolationPreservesNestedClipSnapshotsAcrossRestore` in `graphics/state_test.go`.
- The test creates two nested clip regions with nested graphics-state saves, records an interpolated image at the inner level, restores and records another at the outer level, then restores the unclipped base state and records a third.
- It verifies operation-time clip snapshot depths of 2, 1, and 0, preserves `Interpolate=true` on all three image operations, and checks that the live graphics-state stack and clip stack are empty after both restores.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./graphics -run '^TestDrawImageInterpolation(PreservesNestedClipSnapshotsAcrossRestore|HonorsClipPath|TracksSavedAndRestoredGraphicsState)$' -count=1`.
