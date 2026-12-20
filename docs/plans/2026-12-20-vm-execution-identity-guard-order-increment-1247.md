# Increment 1247 — Guard execution-context identity validation

Date: 2026-12-20
Branch: `main`

## Evidence
- `vm/execution.go`, `Interpreter.Execute` reads `context.identity` and compares it with the interpreter's pinned identity before acquiring the shared `executionGuard`.
- Operator callbacks may replace or mutate context identity while an execution is active. A concurrent or reentrant Execute can therefore read identity outside the guard and return an identity-mismatch error before the intended admission rejection.
- The existing `vm/vm_test.go` regression `TestExecuteRejectsWholeExecutionContextReplacement` explicitly expects a nested Execute to fail with `vm: execution already in progress`, making it a direct guard-order contract.
- Keep all VM regressions in the existing `vm/vm_test.go`; do not add test files.

## Tasks
- [x] Archive this incremental plan before source modification.
- [ ] Acquire the shared execution guard before reading mutable `ExecutionContext.identity`.
- [ ] Preserve the current identity-mismatch error for inactive executions with a replaced identity.
- [ ] Add or strengthen a focused regression in existing `vm/vm_test.go` proving a reentrant Execute after identity replacement is rejected by the active guard.
- [ ] Run gofmt, focused VM tests, full Go tests, race tests, and vet where execution is available.
- [ ] Inspect GitHub Actions for the source/test commits and record job-level evidence.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this archive.

## Validation
- Existing relevant regression: `TestExecuteRejectsWholeExecutionContextReplacement` in `vm/vm_test.go`.
- No test execution result is assumed at planning time.
