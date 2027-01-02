# Increment 560 — shared execution guard identity and stack replacement

- Date: 2026-12-19
- Branch: `main`
- Scope: make reentrancy protection survive replacement of both runtime stack pointers and remain shared by shallow context copies.
- [x] Replace independent stack flags with a shared executionGuard pointer owned by ExecutionContext.
- [x] Protect guard admission/release with a mutex so simultaneous Execute attempts cannot both acquire the same context.
- [x] Initialize the guard in NewExecutionContext and reject contexts without initialized guard state.
- [x] Add regression coverage for callbacks replacing both stacks and attempting nested execution before outer integrity validation.
- [x] Keep tests grouped in existing `vm/vm_test.go`.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50427083702` and Runner Diagnostic `50427083691` failed; job records have no steps or log URLs. No actionable test output is available; root cause remains undetermined.
