# Increment 596 — Loop continuation marker budget exhaustion

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: vm
- Scope: exercise an infinite Loop when its continuation marker attempts to schedule another iteration after the finite execution budget has been consumed by setup and one complete body iteration.
- Rationale: increment 594 covers straight-line exhaustion and increment 595 covers Repeat's continuation marker. Loop is a distinct unbounded control-flow path and must demonstrate the same cleanup and caller-state guarantees without executing another body.
- Test placement: extend existing `vm/vm_test.go`; do not create a dedicated test file.
- Acceptance criteria:
  - [x] Run a Loop whose body updates an accumulator, with a budget that permits setup and exactly one complete body iteration.
  - [x] Assert `errors.Is(err, ErrExecutionLimit)`, exact step count, and zero remaining budget.
  - [x] Assert only the first iteration's accumulator side effect remains; no second iteration starts.
  - [x] Assert private execution stack and every backing slot are cleared.
  - [x] Assert caller-owned execution stack identity and sentinel are restored.
  - [x] Assert repeated Execute is rejected without changing operands or retaining Loop markers.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through current GitHub connection, no pass claimed.
  - [x] CI checked for test commit `5a0a4d8a7ed080e4e757b29a2e1599c270b4a88b`: Go CI run `50432943583` failed and Runner Diagnostic run `50432943682` failed. Both jobs report `steps=null` and `logs_url=null`; no combined status checks were returned. Root cause is not observable from the available GitHub API. CI failure is recorded and does not block the next independent increment.

- Test commit: `5a0a4d8a7ed080e4e757b29a2e1599c270b4a88b`.
