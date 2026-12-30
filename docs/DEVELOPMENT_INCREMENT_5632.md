# Increment 5632 — detached snapshots for interpolated image operations

- Read the latest root `debug.log`: the translated/reflected/rotated CTM and two-axis interpolation tests passed (3.121s, exit 0).
- The log still does not show the Increment 5630/5631 focused clip-path and nested save/restore tests; do not treat those as locally verified.
- Added `TestInterpolatedImageOperationSnapshotsAreFullyDetached` in `graphics/state_test.go`.
- The test records an interpolated image under a clip, mutates the returned accessor snapshot's pixel bytes, matrix, interpolation flag, clip rule, and clip geometry, then checks that a fresh accessor result retains the original stored values.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./graphics -run '^Test(DrawImageInterpolation(PreservesNestedClipSnapshotsAcrossRestore|HonorsClipPath|TracksSavedAndRestoredGraphicsState)|InterpolatedImageOperationSnapshotsAreFullyDetached)$' -count=1`.
