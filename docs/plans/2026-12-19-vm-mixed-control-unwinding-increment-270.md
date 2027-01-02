# Increment 270 — mixed control-flow unwinding and repeated failures

## Goal
Verify the interaction of exit and stop across loop/stopped boundaries, and ensure repeated interpreter errors cannot retain execution markers or pending object references.

## Audited behavior
- exit scans from the execution-stack top for the nearest loop/repeat marker and truncates all pending work through that marker, including any intervening stopped marker.
- stop removes only the nearest stopped marker and its pending procedure work, then pushes true; an enclosing loop marker and continuation remain scheduled.
- Execute defers clearing the active execution stack and restoring the context's previous execution-stack pointer.

## Scope and checklist
- [x] Add an interpreter test where exit crosses a stopped scope and terminates the nearest enclosing loop.
- [x] Verify work inside the stopped procedure and the stopped continuation are discarded, while code after the loop still executes.
- [x] Add a test where stop occurs inside a loop; verify stopped returns true and the loop continuation remains executable until exit.
- [x] Add repeated undefined-name failure coverage on the same Interpreter.
- [x] Verify execution stack length and backing slots are cleared after each failure.
- [x] Verify a subsequent successful Execute works after repeated failures.
- [x] Keep tests in existing vm/vm_test.go; no new test file.
- [x] Archive the plan and update cumulative development records.
- [ ] Run gofmt, focused VM tests, and go test ./....
- [ ] Inspect CI job steps and record whether tests actually ran.

## Validation
Do not mark Go tests passed unless they actually execute. Empty CI job-step lists indicate runner/infrastructure failure and do not block development.


## CI validation record
- Test commit: a0be90d0ed7094cfde4a04614e4074affe1e9e67.
- Runner Diagnostic run 50343046697 (job 155300365284) failed with an empty steps list.
- Go CI run 50343046788 (job 155300366524) failed with an empty steps list.
- Neither job executed test steps. gofmt, focused VM tests, and go test ./... remain unverified; no pass is claimed.
