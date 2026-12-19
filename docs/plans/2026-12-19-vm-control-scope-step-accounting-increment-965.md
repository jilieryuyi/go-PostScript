# VM control-scope execution-step accounting — Increment 965

## Evidence

- Go CI for `c3017af` reports formatting success, but `go test ./...` fails.
- The failures include `TestControlScopeExecutionBudgetExactBoundary` for repeat and stopped.
- `OperatorRegistry.Execute` charges one step through `ExecutionContext.Tick`; the interpreter also charges one step when dispatching execution markers.
- The test table's comments count source literals and control markers but omit the control operator dispatch itself. For example, an empty `stopped` procedure requires a procedure literal, the `stopped` operator, and the completion marker.
- This increment will correct the accounting expectations only if all affected exact/one-below tests consistently demonstrate the same rule. No production behavior will be changed merely to satisfy a mismatched expectation.

## Scope

- Continue directly on `main`.
- Audit all control-scope exact-budget tests in the existing `vm/vm_test.go`.
- Make budget counts explicit and consistent with the runtime's one-step-per-dispatched-object rule.
- Keep VM tests grouped in `vm/vm_test.go`; no new test file.
- Recheck stopped completion tests that assert exact budget, including stack-overflow cleanup.

## Checklist

- [x] Archive this plan before implementation.
- [ ] Audit all affected control-scope budget expectations.
- [ ] Correct only expectations proven inconsistent with runtime step accounting.
- [ ] Update plan, status, and development log incrementally.
- [ ] Trigger and inspect fresh CI; do not claim unverified tests passed.

## Acceptance

- Exact-budget cases succeed at the precise count of dispatched source objects and execution markers.
- One-below cases return `ErrExecutionLimit` and preserve the tested stack invariants.
- Stopped completion emits no result after budget exhaustion.
- No production change unless the audit proves a runtime defect independently of the expected counts.
