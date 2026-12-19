# Increment 610 — reentrant OperatorRegistry callbacks and panic-side effects

- Date: 2026-12-19
- Branch: main
- Status: Planned; implementation pending
- Module: vm
- Scope: define and verify registry behavior when an operator callback re-enters registry APIs, registers another operator, executes it recursively, and then returns an error or panics.
- Rationale: OperatorRegistry deliberately releases its read lock before invoking extension callbacks. This avoids deadlocks when callbacks inspect or mutate the registry. The behavior needs regression coverage, including the boundary that registry mutations are independent side effects and are not rolled back by a later callback panic.
- Test placement: extend registry-focused tests in `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [ ] An operator callback can call Has and Names on its own registry without deadlock.
  - [ ] A callback can register a second operator and invoke it recursively through the same registry.
  - [ ] Nested execution returns the expected result and execution budget accounting remains consistent.
  - [ ] A registration completed before a callback panic remains registered and callable afterward.
  - [ ] Panic is converted to the documented operator error and the registry remains usable.
  - [ ] Run formatting and Go tests where possible; report unavailable validation honestly.
  - [ ] Record CI independently; CI failures do not block subsequent increments.
