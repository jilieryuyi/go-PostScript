# Increment 593 — successful interpreter execution restores the caller's execution stack

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: vm
- Scope: interpreter execution lifecycle; no production change unless the regression test exposes a defect.
- Rationale: increment 592 verifies restoration and reuse after an execution error. Add the complementary success-path invariant so caller-owned execution-stack state is preserved regardless of outcome.
- Test placement: append one cohesive test to the existing `vm/vm_test.go`; do not create a one-case test file.
- Acceptance criteria:
  - [ ] Seed a caller-owned execution stack with a sentinel before constructing the interpreter.
  - [ ] Execute a simple successful program.
  - [ ] Verify the interpreter's private execution stack is empty after completion.
  - [ ] Verify the context points back to the exact caller-owned stack and its sentinel remains unchanged.
  - [ ] Verify operand results are preserved.
  - [ ] Run `gofmt`, `go test ./vm`, and `go test ./...` when a runnable Go environment is available; do not claim unexecuted tests passed.
  - [ ] Record CI outcome separately; CI failure does not block the next independent batch.
