# Increment 272 — control operators outside their required scopes

## Goal
Verify that `exit` and `stop` reject execution when their matching control scope is absent, without corrupting the operand stack or leaking execution state.

## Audit findings
- `operatorExit` searches the active execution stack for the nearest loop/repeat marker and returns an error when none exists.
- `operatorStop` checks operand capacity, then searches for a stopped marker; when none exists it returns an error before pushing a result.
- `Interpreter.Execute` defers execution-stack clearing and restoration of the previous context stack pointer on all error paths.

## Scope and checklist
- [x] Add an interpreter test for `exit` outside loop/repeat; verify it errors and leaves the operand stack unchanged.
- [x] Add an interpreter test for `stop` outside stopped; verify it errors and preserves operands already produced by earlier source objects.
- [x] Verify both error paths clear the execution stack and restore the context's prior execution-stack pointer.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [x] Commit the focused test and archive this incremental plan.
- [ ] Run gofmt and focused VM tests.
- [ ] Run `go test ./...`.
- [ ] Inspect CI job steps and record whether test commands actually executed.

## Validation policy
Do not claim tests passed unless they actually ran. CI runner failures with empty job-step lists are infrastructure failures and do not block subsequent increments.

## CI validation record
- Test commit: `184f62e9bc2896c8c3e4ef6e0a85226657723d98`.
- Runner Diagnostic run `50343780747` (job `155302931836`) failed with `steps=null` and no log URL.
- Go CI run `50343780795` (job `155302932703`) failed with `steps=null` and no log URL.
- Neither job exposed executed steps; gofmt, focused VM tests, and `go test ./...` remain unverified. No pass is claimed.
