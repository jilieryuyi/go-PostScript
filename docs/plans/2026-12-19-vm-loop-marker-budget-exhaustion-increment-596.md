# Increment 596 — Loop continuation marker budget exhaustion

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: vm
- Scope: exercise an infinite Loop when its continuation marker attempts to schedule another iteration after the finite execution budget has been consumed by setup and one complete body iteration.
- Rationale: increment 594 covers straight-line exhaustion and increment 595 covers Repeat's continuation marker. Loop is a distinct unbounded control-flow path and must demonstrate the same cleanup and caller-state guarantees without executing another body.
- Test placement: extend existing `vm/vm_test.go`; do not create a dedicated test file.
- Acceptance criteria:
  - [ ] Run a Loop whose body updates an accumulator, with a budget that permits setup and exactly one complete body iteration.
  - [ ] Assert `errors.Is(err, ErrExecutionLimit)`, exact step count, and zero remaining budget.
  - [ ] Assert only the first iteration's accumulator side effect remains; no second iteration starts.
  - [ ] Assert private execution stack and every backing slot are cleared.
  - [ ] Assert caller-owned execution stack identity and sentinel are restored.
  - [ ] Assert repeated Execute is rejected without changing operands or retaining Loop markers.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...` when a runnable environment is available; do not claim unexecuted tests passed.
  - [ ] Record CI independently; CI failure/unavailability does not block the next increment.
