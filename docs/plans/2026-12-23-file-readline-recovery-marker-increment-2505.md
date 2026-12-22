# Increment 2505 — File readline recovery marker consumption contract

## Goal
Close the focused coverage gap in the File-level readline error-recovery marker API without expanding the test-file footprint.

## Constraints
- Work directly on `main`.
- Keep File regressions grouped in `object/object_test.go`; do not create a test file.
- Preserve existing marker ownership and terminal cleanup behavior.
- Ignore all CI results and do not claim tests passed unless run locally.

## Scope and checklist
- [x] Review `MarkReadLineErrorRecovery`, `ConsumeReadLineErrorRecovery`, and their interaction with terminal `Close`.
- [x] Inspect existing grouped Object tests: marker setting and Close cleanup are covered, but successful one-shot consumption is not directly asserted.
- [ ] Add one focused regression in `object/object_test.go` for active consumption, one-shot clearing, and re-arming.
- [ ] Re-check nil/closed behavior against existing coverage; avoid duplicating the existing Close cleanup test.
- [ ] Record implementation/test findings and update the development plan, log, and status.
- [ ] Run the focused Object test and full Go suite if a local Go workspace is available; otherwise leave runtime verification pending.

## Findings
The marker setter is a no-op for nil/closed files. The consumer returns false for nil/closed files or an unset marker; when set on an open file, it returns true and clears the marker. Existing tests covered marker cleanup during Close and false return after Close, but did not directly exercise the successful one-shot consume path.

## Status
In progress — source contract reviewed; one grouped regression and documentation updates remain.
