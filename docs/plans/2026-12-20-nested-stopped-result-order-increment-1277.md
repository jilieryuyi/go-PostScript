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
- [ ] Correct expected operand order in existing `vm/vm_test.go`.
- [ ] Recheck the adjacent assertions and ensure no new test file is created.
- [ ] Wait for/inspect CI after the source test commit; do not treat queued or cancelled runs as passing.
