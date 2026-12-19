# Increment 547 — execution startup batch preflight

## Finding
Interpreter.Execute initialized its execution stack by repeatedly calling Push. The failure path cleared the stack, so no residual state escaped Execute, but capacity was not validated as one batch before mutation.

## Change
- Replace the per-object startup loop with pushExecutionObjects.
- Reuse the existing total-capacity preflight and single append implementation.
- Add TestExecutePreflightsInitialProgramBatch to the existing vm/vm_test.go. It verifies ErrStackOverflow, an empty execution stack after rejection, and an unchanged operand stack.
- No new test file.

## Validation
- Remote source inspection and commit verification only.
- Local gofmt, go test ./vm, and go test ./... were not executed through this GitHub connection.
- CI status checked after commit; infrastructure/CI failures do not block the next increment.

## Checklist
- [x] Preflight the complete initial program batch before scheduling.
- [x] Add grouped regression coverage.
- [ ] Run gofmt and Go tests.
- [ ] Record CI outcome.
