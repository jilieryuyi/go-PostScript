# Increment 601 — recoverable operator error and interpreter reuse

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: vm
- Scope: fail one Execute with a deliberate custom operator error, verify execution-state cleanup, then run a valid program with the same Interpreter and ExecutionContext.
- Test placement: append one focused test to `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [ ] A program pushes a durable operand and then invokes a custom operator returning a sentinel error.
  - [ ] Execute returns that exact error and clears private execution stack/backing slots.
  - [ ] Caller execution stack identity and sentinel are restored.
  - [ ] A subsequent valid Execute on the same interpreter/context succeeds and appends its result without losing the earlier operand.
  - [ ] Step accounting advances and remains within budget.
  - [ ] Run gofmt and Go tests when available; do not claim unexecuted tests passed.
  - [ ] Record CI independently; failure does not block subsequent increments.
