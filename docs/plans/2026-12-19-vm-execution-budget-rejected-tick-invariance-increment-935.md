# Execution-context exhausted-budget accounting — Increment 935

## Goal

Strengthen the VM execution-budget contract: a rejected Tick at zero or exhausted budget must be observationally non-mutating. Repeated rejected ticks must not increment Steps or alter RemainingBudget.

## Audit

- Existing `TestExecutionContextBudget` covers normal increments, exhaustion, constructor validation, and nil receivers.
- It does not explicitly assert that repeated failed ticks preserve the exact accounting state at zero budget and after exhaustion.
- Keep this regression in the existing `vm/vm_test.go`; do not create another test file.

## Checklist

- [x] Inspect the current `main` branch and existing ExecutionContext budget tests.
- [x] Archive this incremental plan before implementation.
- [ ] Add a focused table-driven regression for zero-budget and exhausted-budget repeated Tick calls.
- [ ] Assert `ErrExecutionLimit`, stable Steps, and stable RemainingBudget after every rejected call.
- [ ] Append the increment to development plan, status, and log.
- [ ] Record local Go validation as unavailable unless actual command output is obtained; do not claim tests pass.

## Acceptance

The test proves that rejected ticks never mutate execution accounting, including repeated calls, while preserving the existing single-file VM test organization. CI failures do not block subsequent planned work.
