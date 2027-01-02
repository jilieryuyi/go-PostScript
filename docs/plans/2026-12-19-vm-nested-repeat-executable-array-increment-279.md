# Increment 279 — nested repeat with dynamic executable arrays

## Goal
Exercise control-scope scheduling across nested repeat markers when a procedure body contains an executable array backed by a runtime `object.Array`. This covers the hand-off between procedure expansion, executable-array materialization, and nested repeat rescheduling.

## Audit findings
- Existing tests cover repeat counts, nested repeat/loop exits, and executable procedure invocation separately.
- No focused end-to-end regression combined nested repeat scopes with a dynamically backed executable array inside the repeated procedure.
- The test uses an observable arithmetic accumulator so execution order and repeated dispatch are verified, not merely stack cleanup.

## Scope and checklist
- [x] Add a nested repeat test with an executable array backed by `object.ArrayFrom`.
- [x] Verify the executable array's values execute in source order on every inner iteration.
- [x] Verify nested and outer repeat scopes complete with the expected accumulated result.
- [x] Assert the operand stack contains only the expected result and the execution stack is empty.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [x] Archive this increment and update cumulative development records.
- [ ] Run gofmt, focused VM tests, and `go test ./...`.
- [ ] Inspect CI job steps and record whether test commands actually executed.

## Validation policy
No test pass is claimed unless the command actually ran. Empty CI runner jobs are infrastructure failures and do not block subsequent development.


## CI validation record
- Test commit: `15ebe885eafc5429440fe675af30e34cdede7754`.
- Go CI run `50346107240` (job `155311014558`) and Runner Diagnostic run `50346107444` (job `155311020608`) both failed with `steps=null` and no job log URLs.
- No test command execution is evidenced. gofmt, focused VM tests, and `go test ./...` remain unverified; no pass is claimed.
