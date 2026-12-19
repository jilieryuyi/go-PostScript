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
- CI is triggered by the main-branch commit and will be recorded in the development status/log separately.

### Checklist
- [x] Add shared operand-stack preflight.
- [x] Add callback non-invocation regression test.
- [x] Verify execution budget is unchanged on invalid dispatch.
- [x] Keep tests in vm/vm_test.go.
- [ ] Record CI result.
