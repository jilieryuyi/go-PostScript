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
- [x] Audited all affected control-scope budget expectations.
- [x] Corrected expectations proven inconsistent with runtime step accounting.
- [x] Updated plan, status, and development log incrementally.
- [ ] Trigger and inspect fresh CI; do not claim unverified tests passed.

## Implementation

- Updated `TestControlScopeExecutionBudgetExactBoundary`: repeat(2) now counts two literals, the repeat operator dispatch, and two marker dispatches (5 steps); repeat(0) counts two literals plus the operator dispatch (3); empty stopped counts procedure literal, stopped operator dispatch, and completion marker (3).
- Updated `TestStoppedExactBudgetCompletionRejectsSubsequentWork` to use the same 3-step exact boundary.
- Rebuilt `TestStoppedCompletionStackOverflowPreservesOperandsAndCleansExecutionState` so the procedure body fills the operand stack; the overflow now occurs at stopped completion, rather than prematurely while pushing a second top-level operand.
- All changes remain in existing `vm/vm_test.go`; no production code and no additional test files.
- Test commit: `1ed484d`. Fresh CI pending.

## Acceptance

- Exact-budget cases succeed at the precise count of dispatched source objects and execution markers.
- One-below cases return `ErrExecutionLimit` and preserve the tested stack invariants.
- Stopped completion emits no result after budget exhaustion.
- No production change unless the audit proves a runtime defect independently of the expected counts.
