# Increment 606 — recover interpreter state after a panicking operator callback

- Date: 2026-12-19
- Branch: main
- Status: Planned; implementation pending
- Module: vm
- Scope: exercise the complete interpreter recovery path when a registered extension operator panics after earlier objects have been scheduled and evaluated.
- Rationale: OperatorRegistry.Execute converts callback panics into errors, while Interpreter.Execute owns cleanup of pending execution objects, caller execution-stack restoration, and interpreter reuse. Existing recovery coverage exercises returned errors; add explicit panic-path coverage to protect the boundary between these layers.
- Test placement: extend the existing recoverable operator/interpreter reuse test area in `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Register a callback that panics after a prior operand has been evaluated and another executable object remains pending.
  - [ ] Verify panic is converted into a contextual operator error.
  - [ ] Verify pending execution work and all private execution backing slots are cleared.
  - [ ] Verify caller execution stack identity and sentinel are restored, and prior operand state is preserved.
  - [ ] Reuse the same interpreter successfully after the panic.
  - [ ] Run formatting and Go tests where possible; report unavailable validation honestly.
  - [ ] Record CI independently; CI failures do not block subsequent increments.
