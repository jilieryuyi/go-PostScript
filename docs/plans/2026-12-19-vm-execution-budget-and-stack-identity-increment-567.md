# Increment 567 — execution budget and stack identity boundaries

- Date: 2026-12-19
- Branch: `main`
- [x] Audit built-in numeric operators: operands are inspected before mutation, and existing regression tests cover division-by-zero and invalid operand preservation; no broader operand-stack rollback contract is introduced without language-semantic evidence.
- [x] Add a multi-call Execute regression proving execution steps and budget are cumulative across calls and cannot be reset by starting another program.
- [x] Add a final-operator regression proving replacing the OperandStack cannot make Execute report success; deferred integrity validation must restore the original stack pointer and reject the execution.
- [x] Verify the interpreter can be reused after the rejected stack replacement.
- [x] Keep tests grouped in `vm/vm_test.go`.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; unavailable through the current GitHub connection, no pass claimed.
- [x] Record CI outcome: Go CI `50428558844` and Runner Diagnostic `50428558864` failed; both job records expose `steps=null` and `logs_url=null`, so no test output or actionable failure cause is available.
