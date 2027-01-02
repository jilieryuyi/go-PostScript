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
- [x] Acquire the shared execution guard before reading mutable `ExecutionContext.identity` and defer all mutable interpreter/context validation until admission succeeds.
- [x] Preserve the current identity-mismatch error for inactive executions with a replaced identity.
- [x] Retain the whole-context-replacement reentry regression and add `TestExecuteChecksContextIdentityAfterGuardAdmission` in existing `vm/vm_test.go`.
- [ ] Run gofmt, focused VM tests, full Go tests, race tests, and vet where execution is available.
- [x] Inspect GitHub Actions: Go CI #3372 was cancelled while queued with no steps; no run is visible for the final test commit.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this archive.

## Validation
- Source commit: `cb9a618f8f78627d592f45d94b66886571833502`.
- Test commit: `09f8c7a4e9fe27f8ff6d5e7d1b9c46789b02e5e5`.
- Existing reentry regression: `TestExecuteRejectsWholeExecutionContextReplacement`; new inactive mismatch/reuse regression: `TestExecuteChecksContextIdentityAfterGuardAdmission`.
- All tests remain in `vm/vm_test.go`; no new test file.
- Go CI #3372 was cancelled while queued, with no steps/logs; no workflow run is visible for the final test commit.
- Local gofmt, focused VM tests, full tests, race, fuzz, and vet remain unverified; no pass is claimed.
