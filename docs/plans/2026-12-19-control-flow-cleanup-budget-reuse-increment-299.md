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
- [ ] Add control-flow cleanup and exhausted-budget reuse regressions.
- [ ] Fix any confirmed defect without broad unrelated refactoring.
- [ ] Inspect source/test diffs and workflow outcomes.
- [ ] Update total plan, status, and log.

## Validation
Do not claim gofmt or Go tests passed unless actually executed. If unavailable, mark them unexecuted.
