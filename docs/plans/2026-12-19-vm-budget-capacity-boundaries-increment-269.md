# Increment 269 — execution budget and scheduling capacity boundaries

## Goal
Exercise bounded execution failure paths and verify that internal control markers are discarded, the interpreter's execution stack is reusable, and operands/dictionary scopes are not partially mutated by a rejected loop schedule.

## Audit findings
- ExecutionContext.Tick returns ErrExecutionLimit once the shared budget is exhausted.
- Execute defers ExecutionStack.Clear on all post-validation return paths; Clear zeroes occupied backing slots.
- operatorLoop preflights procedure children plus its private marker against remaining execution-stack capacity before consuming the procedure operand.
- The current bounded-stack path should preserve the procedure operand when loop scheduling cannot fit.

## Scope and checklist
- [x] Add a nested loop/stopped execution-budget exhaustion regression test.
- [x] Verify ErrExecutionLimit is returned and all pending marker/object slots are zeroed.
- [x] Verify dictionary stack depth remains at its initial systemdict/userdict scope after budget exhaustion.
- [x] Add a loop scheduling-capacity failure regression test.
- [x] Verify ErrStackOverflow is returned before consuming the procedure operand.
- [x] Verify execution stack is cleared and dictionary stack is unchanged after capacity failure.
- [x] Keep tests in existing vm/vm_test.go; no new test file and no production changes required by the inspected paths.
- [x] Archive this plan and update cumulative development records.
- [ ] Run gofmt, focused VM tests, and go test ./....
- [ ] Inspect CI jobs and steps; record whether tests actually ran.

## Validation
No test pass is claimed without execution. Empty CI job-step lists are infrastructure failures and do not block continued development.


## CI validation record
- Test commit: 286445a526e1ccd767492682bd8c0deca7275681.
- Go CI run 50342699497 (job 155299161855) failed with an empty steps list.
- Runner Diagnostic run 50342699539 (job 155299162306) failed with an empty steps list.
- Neither job executed test steps. gofmt, focused VM tests, and go test ./... remain unverified; no pass is claimed.
