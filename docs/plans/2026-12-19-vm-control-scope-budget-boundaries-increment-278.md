# Increment 278 — control-scope execution-budget boundaries

## Goal
Make execution-budget accounting around control-scope markers explicit and regression-tested. Exact-budget programs should complete; reducing the budget by one should fail deterministically without leaving execution markers or reporting a stopped scope as normally completed.

## Audit findings
- Existing tests covered budget exhaustion during loop/repeat/stopped execution.
- Exact-budget success boundaries were not explicitly compared with the same program at a one-step-smaller budget.
- Empty procedures isolate marker-dispatch accounting from body work and make repeat-zero behavior easy to distinguish from actual iterations.

## Scope and checklist
- [x] Add a table-driven exact-budget / one-below test for repeat with two empty iterations.
- [x] Cover repeat zero iterations and assert its marker-free budget cost.
- [x] Cover normal completion of an empty stopped procedure.
- [x] Assert exact-budget execution succeeds and one-below execution returns `ErrExecutionLimit`.
- [x] Assert the step counter stops at the configured budget and the execution stack is cleared.
- [x] Assert stopped does not emit its normal-completion boolean when its marker cannot consume a step.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [x] Archive this increment and update cumulative development records.
- [ ] Run gofmt, focused VM tests, and `go test ./...`.
- [ ] Inspect CI job steps and record whether test commands actually executed.

## Validation policy
Do not claim tests passed unless commands actually ran. CI runner failures with empty job-step lists are infrastructure failures and do not block subsequent increments.


## CI validation record
- Test commit: `b9f92d192885289b5a8db51dd55934aec67cdf58`.
- Go CI run `50345764908` (job `155309803685`) and Runner Diagnostic run `50345765130` (job `155309802957`) both failed with `steps=null` and no job log URLs.
- Neither job exposed executed steps; gofmt, focused VM tests, and `go test ./...` remain unverified. No pass is claimed.
