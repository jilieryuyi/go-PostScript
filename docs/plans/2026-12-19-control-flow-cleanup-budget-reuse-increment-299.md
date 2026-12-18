# Increment 299 — Control-flow cleanup and exhausted-budget reuse

## Goal
Verify and harden execution-state cleanup across stopped/loop/repeat control flow, errors, and exhausted execution budgets.

## Audit questions
- Does `stop` discard pending work through the nearest stopped marker and leave no control marker references?
- Does `exit` remove only the nearest loop/repeat scope and preserve outer scopes?
- When a control-flow operator fails or the execution budget is exhausted, does Execute clear all pending execution objects and restore dictionary scopes?
- Is the budget intentionally cumulative across Execute calls, and is exhausted-budget reuse deterministic without corrupting stacks?

## Scope
- Inspect the existing implementations and tests before changing behavior.
- Add focused lifecycle regressions to existing `vm/vm_test.go`; do not create another test file.
- Fix only demonstrated cleanup defects; preserve PostScript control-flow semantics and cumulative budget accounting.
- Record exact verification/CI state. CI failures do not block further increments.

## Checklist
- [x] Audit current execution marker implementation and cleanup paths.
- [x] Archive this incremental plan before implementation.
- [x] Add an end-to-end loop budget-exhaustion regression covering pending control-marker cleanup, backing-slot reference clearing, dictionary-scope rollback, and deterministic exhausted-budget reuse.
- [x] Audit found no additional production defect in the examined marker cleanup paths; existing remove/clear logic already clears discarded backing slots, so no unnecessary production change was made.
- [x] Inspect source/test diffs and workflow outcomes.
- [x] Update total plan, status, and log.

## Validation
Do not claim gofmt or Go tests passed unless actually executed. If unavailable, mark them unexecuted.


## Implementation record
- No production change was warranted: `removeNearestMarker`, `removeThroughMarker`, `ExecutionStack.Clear`, and Execute's deferred dictionary rollback already clear discarded references and restore dictionary entries on execution errors.
- Added `TestExecuteBudgetExhaustionClearsControlScopesAndRestoresDictionaryStack` to existing `vm/vm_test.go`.
- The regression forces an empty infinite loop to exhaust a cumulative budget after a temporary dictionary scope is pushed. It checks the permanent dictionary stack is restored, all execution-stack backing slots are zeroed, and a subsequent Execute deterministically returns `ErrExecutionLimit` without leaving pending work.
- Test commits: `aff261f0c31e20f78019d28197790668264b9cf6`, `e716f6135542a9bad1472bbeedbc63c612a60658`.

## Validation record
- Test diff inspected; test remains consolidated in `vm/vm_test.go`.
- gofmt and Go tests have not been executed.
- Go CI and Runner Diagnostic both failed for both test commits; root cause remains unknown and CI failure is non-blocking.
