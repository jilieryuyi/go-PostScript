# Increment 601 — recoverable operator error and interpreter reuse

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: vm
- Scope: fail one Execute with a deliberate custom operator error, verify execution-state cleanup, then run a valid program with the same Interpreter and ExecutionContext.
- Test placement: append one focused test to `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [x] A program pushes a durable operand and then invokes a custom operator returning a sentinel error.
  - [x] Execute returns that exact error and clears private execution stack/backing slots.
  - [x] Caller execution stack identity and sentinel are restored.
  - [x] A subsequent valid Execute on the same interpreter/context succeeds and appends its result without losing the earlier operand.
  - [x] Step accounting advances and remains within budget.
  - [ ] Run gofmt and Go tests; not executed through current GitHub connection, no pass claimed.
  - [ ] CI checked for test commit `05bbcb4e5a6b1443f483ad1e3d9f5c0b8cc8bba0`: Go CI run `50433622697` and Runner Diagnostic run `50433622698` were queued at the time of inspection; final outcomes pending. CI status does not block subsequent independent work.

- Test commit: `05bbcb4e5a6b1443f483ad1e3d9f5c0b8cc8bba0`.
