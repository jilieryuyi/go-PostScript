## Increment 543 — operator registry missing-stack preflight

### Goal
Harden the shared operator dispatch boundary so a malformed execution context cannot reach a registered callback with a missing operand stack.

### Finding
- Individual built-in operators have accumulated nil-context and nil-stack guards, but OperatorRegistry.Execute itself only rejected a nil context.
- A registered callback could therefore be invoked with context.OperandStack == nil; a custom callback could panic or perform partial side effects.
- Dispatch called Tick before the callback, so structural validation belongs before budget consumption.

### Implementation
- Added a nil operand-stack preflight to OperatorRegistry.Execute after operator-name resolution and before Tick.
- Unknown operator behavior remains unchanged.
- Added TestOperatorRegistryRejectsMissingOperandStackBeforeDispatch to the existing vm/vm_test.go.
- The test checks that dispatch returns an error, does not invoke the callback, and does not consume an execution step.
- No new test file was created; related VM dispatch tests remain colocated.

### Validation
- Local gofmt, go test ./vm, and go test ./... are not executable through the current GitHub connection; no local pass is claimed.
- No Go CI or Runner Diagnostic workflow run was associated with commit dfd6dd41fa0689799520f7190ac54509c635ac61 when checked. The newest visible runs, 50421433849 and 50421433855, belong to earlier commit b0a833145dc7920b7aba047767c3b1df6f755ee9 and both failed without exposing test output; they are not results for Increment 543.

### Checklist
- [x] Add shared operand-stack preflight.
- [x] Add callback non-invocation regression test.
- [x] Verify execution budget is unchanged on invalid dispatch.
- [x] Keep tests in vm/vm_test.go.
- [x] Record CI result: no workflow run is associated with this commit; earlier failed runs belong to a different commit.


### CI follow-up
- Go CI run 50424245976 and Runner Diagnostic run 50424245950 both completed with failure for implementation commit dfd6dd41fa0689799520f7190ac54509c635ac61.
- Both jobs exposed steps=null and logs_url=null; log retrieval returned BlobNotFound. No test output or actionable root cause is available.
- This is recorded as a CI/infrastructure failure of unknown cause. It is not a passing test result, and it does not block the next independent development increment.
- [x] Record CI result and unavailable diagnostics.
