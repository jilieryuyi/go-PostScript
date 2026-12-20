# Increment 1277 — nested stopped result ordering

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3421 Race log fails `TestNestedStoppedCleanupPreservesOnlyLiveOuterScope` at the final operand-order assertion.
- The test's own observer requires the outer procedure's integer `8` to remain pending above the outer `Stopped` marker. LIFO execution therefore executes `8` before the marker emits the normal-completion boolean `false`.
- PostScript `stopped` runs the procedure to completion and then pushes `false`; values produced by the procedure remain below that result on the operand stack. The test's expected bottom-to-top order must therefore be `true, 8, false, 42`, not `true, false, 8, 42`.
- This increment changes only the incorrect regression expectation; no VM production behavior is changed.

## Tasks
- [x] Archive plan before test edit.
- [x] Correct expected operand order in existing `vm/vm_test.go`.
- [x] Recheck adjacent assertions; only the expected bottom-to-top sequence changed, and no new test file was created.
- [ ] Wait for/inspect CI after the source test commit; do not treat queued or cancelled runs as passing.


## Implementation
- Test commit: `bd11d841bb1516817846e8e932a433c7b99026e1`.
- Correct expected bottom-to-top operand order to `true, 8, false, 42`: the outer procedure's pending integer is executed before the `Stopped` marker emits its normal-completion boolean.
- No production code changed. CI validation pending.
