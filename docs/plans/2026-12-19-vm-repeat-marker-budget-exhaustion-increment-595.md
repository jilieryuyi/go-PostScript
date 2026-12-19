# Increment 595 — Repeat iteration marker budget exhaustion

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: vm
- Scope: exercise execution-budget exhaustion specifically at the Repeat continuation marker, after one complete body iteration but before scheduling the next iteration.
- Rationale: increment 594 covers straight-line dispatch exhaustion. Repeat uses an internal control marker that consumes budget and reschedules procedure work; the transition must not leak marker state or execute a partial next iteration.
- Test placement: extend existing `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Execute a three-iteration Repeat with a budget that permits the setup and exactly one complete body iteration but not its continuation marker.
  - [ ] Assert `errors.Is(err, ErrExecutionLimit)` and exact step/budget accounting.
  - [ ] Assert exactly the first iteration's operand side effects remain and later iterations do not run.
  - [ ] Assert execution stack length and backing references are cleared.
  - [ ] Assert caller-owned execution stack and sentinel are restored.
  - [ ] Assert subsequent Execute cannot proceed with exhausted budget and does not leave stale markers.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...` when a runnable environment is available; do not claim unexecuted tests passed.
  - [ ] Record CI independently; CI failure/unavailability does not block the next independent increment.
