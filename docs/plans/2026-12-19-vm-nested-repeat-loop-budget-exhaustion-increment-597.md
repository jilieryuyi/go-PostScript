# Increment 597 — nested Repeat and Loop budget exhaustion

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: vm
- Scope: exercise a finite outer Repeat whose body enters an unbounded inner Loop, then exhaust the budget at the inner Loop continuation boundary.
- Rationale: increments 595 and 596 test each continuation independently. This case verifies that a failure inside the nested Loop aborts the enclosing Repeat without scheduling either another inner iteration or the next outer Repeat iteration.
- Test placement: extend existing `vm/vm_test.go`; do not create a dedicated test file.
- Acceptance criteria:
  - [x] Build an outer multi-iteration Repeat containing an inner infinite Loop with a visible accumulator side effect.
  - [x] Choose a finite budget that allows exactly one inner Loop body iteration and then fails at its continuation marker.
  - [x] Assert `errors.Is(err, ErrExecutionLimit)`, exact steps, and zero remaining budget.
  - [x] Assert only the first inner iteration's side effect remains; neither inner nor outer next iteration starts.
  - [x] Assert private execution stack/backing slots are cleared and caller-owned stack identity/sentinel are restored.
  - [x] Assert repeated Execute does not change operands, steps, or pending work.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through current GitHub connection, no pass claimed.
  - [ ] Record CI independently; CI failure/unavailability does not block the next increment.

- Test commit: `ebf6da9f17ebb38694c526b6cc0605a2a8b91649`.
