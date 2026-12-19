# Increment 597 — nested Repeat and Loop budget exhaustion

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: vm
- Scope: exercise a finite outer Repeat whose body enters an unbounded inner Loop, then exhaust the budget at the inner Loop continuation boundary.
- Rationale: increments 595 and 596 test each continuation independently. This case verifies that a failure inside the nested Loop aborts the enclosing Repeat without scheduling either another inner iteration or the next outer Repeat iteration.
- Test placement: extend existing `vm/vm_test.go`; do not create a dedicated test file.
- Acceptance criteria:
  - [ ] Build an outer multi-iteration Repeat containing an inner infinite Loop with a visible accumulator side effect.
  - [ ] Choose a finite budget that allows exactly one inner Loop body iteration and then fails at its continuation marker.
  - [ ] Assert `errors.Is(err, ErrExecutionLimit)`, exact steps, and zero remaining budget.
  - [ ] Assert only the first inner iteration's side effect remains; neither inner nor outer next iteration starts.
  - [ ] Assert private execution stack/backing slots are cleared and caller-owned stack identity/sentinel are restored.
  - [ ] Assert repeated Execute does not change operands, steps, or pending work.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...` when a runnable environment is available; do not claim unexecuted tests passed.
  - [ ] Record CI independently; CI failure/unavailability does not block the next increment.
