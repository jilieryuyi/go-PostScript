# Increment 275 — malformed control-marker safety and lifecycle cleanup

## Goal
Harden execution-marker handling against malformed internal marker payloads, ensuring malformed markers produce deterministic errors rather than panics and that interpreter cleanup remains complete.

## Audit findings
- `hasMarker` dereferenced a typed nil `*executionMarker` held in an InvalidKind object's interface payload.
- `removeNearestMarker` also needed to explicitly ignore typed nil marker payloads.
- `Interpreter.Execute` treated a typed nil marker as a valid marker and dereferenced its kind after ticking the execution budget.
- `pushProcedureScope` dereferenced a nil marker before validating its input.

## Scope and checklist
- [x] Make marker lookup ignore typed nil marker pointers.
- [x] Make marker removal ignore typed nil marker pointers without mutating the stack.
- [x] Reject nil marker input in `pushProcedureScope` with a deterministic error.
- [x] Make `Execute` return `vm: nil execution marker` before ticking the budget.
- [x] Add direct stack tests for nil marker lookup/removal and nil scope scheduling.
- [x] Add interpreter coverage for the error, backing-slot cleanup, and restoration of the prior context execution-stack pointer.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [x] Archive this increment and update cumulative development records.
- [ ] Run gofmt and focused VM tests.
- [ ] Run `go test ./...`.
- [ ] Inspect CI job steps and record whether test commands actually executed.

## Validation policy
Do not claim tests passed unless commands actually ran. CI runner failures with empty job-step lists are infrastructure failures and do not block subsequent increments.


## CI validation record
- Test commit: `e933c6736a859235fb24a8cce73e3b27664653da`.
- Runner Diagnostic run `50344829576` (job `155306561278`) and Go CI run `50344829117` (job `155306564631`) both failed with `steps=null` and no log URLs.
- Neither job exposed executed steps; gofmt, focused VM tests, and `go test ./...` remain unverified. No pass is claimed.
