# Increment 5633 — image snapshot matrix semantics and reset lifecycle

- Read the latest root `debug.log`. The previous focused graphics command failed only in `TestInterpolatedImageOperationSnapshotsAreFullyDetached`: the test expected the input image matrix, while `ImageOperation.Matrix` intentionally records the composed device-to-image transform.
- Corrected the assertion to the actual composed matrix for the fixture (`A=2, D=1, TX=-0.5`); this is a test expectation correction, not a production rendering change.
- Added `TestResetPaintOperationsPreservesInterpolatedImageGraphicsState`: it records an interpolated image under a translated CTM and clip, resets paint snapshots, verifies image history is cleared while CTM and live clip survive, then redraws and checks interpolation, clip snapshot, and monotonic operation sequence.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./graphics -run '^Test(InterpolatedImageOperationSnapshotsAreFullyDetached|ResetPaintOperationsPreservesInterpolatedImageGraphicsState|DrawImageInterpolation(PreservesNestedClipSnapshotsAcrossRestore|HonorsClipPath|TracksSavedAndRestoredGraphicsState))$' -count=1`.
