# Increment 608 — same-interpreter concurrent and callback-driven reentry isolation

- Date: 2026-12-19
- Branch: main
- Status: Planned; implementation pending
- Module: vm
- Scope: verify that the shared execution guard rejects concurrent/reentrant calls made through the same Interpreter instance without touching its in-flight execution stack.
- Rationale: Existing tests cover concurrent calls through two Interpreter instances sharing one context. The same-instance path additionally shares the exact same ExecutionStack object; a rejected second call must not clear or otherwise disturb the first call's pending objects.
- Test placement: extend the existing execution guard tests in `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Block the first execution inside an operator while a later program object remains pending.
  - [ ] Attempt Execute concurrently through the same Interpreter instance and assert the in-progress error.
  - [ ] Verify the rejected call does not clear, append to, or otherwise mutate the first call's execution stack or operand state.
  - [ ] Release the first call and verify it completes in source order and leaves no pending work.
  - [ ] Reuse the same Interpreter after release.
  - [ ] Run formatting and Go tests where possible; report unavailable validation honestly.
  - [ ] Record CI independently; CI failures do not block subsequent increments.
