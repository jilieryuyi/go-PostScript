# Increment 271 — nested repeat unwinding and initial scheduling cleanup

## Goal
Extend mixed-control coverage to repeat scopes and verify Execute cleanup when initial program scheduling partially fills a bounded execution stack.

## Audit findings
- exit searches downward for the nearest loop or repeat marker, so an intervening stopped marker is removed as part of unwinding.
- stop removes only the nearest stopped marker; repeat/loop markers below it remain scheduled.
- Execute installs cleanup defers before pushing initial program objects. If a later initial Push overflows, the deferred Clear and context-pointer restoration should run.

## Checklist
- [x] Test exit inside stopped nested in repeat nested in loop; verify it exits repeat, preserves outer loop execution, and discards pending stopped/repeat work.
- [x] Test stop inside stopped nested in repeat; verify both repeat iterations continue and each stopped returns true.
- [x] Test initial scheduling overflow after a partial push; verify execution stack length and backing slots are cleared.
- [x] Verify the context's prior ExecutionStack pointer is restored after initial scheduling failure.
- [x] Keep tests in vm/vm_test.go; no new test file.
- [x] Archive this increment and update cumulative development records.
- [ ] Run gofmt, focused VM tests, and go test ./....
- [ ] Inspect CI job steps and record actual execution status.

## Validation policy
Do not report tests as passing unless they actually ran. Empty CI job-step lists are infrastructure failures and do not block development.


## CI validation record
- Test commit: d01416f7172bbe5aecc2a2031a97d435efc06d98.
- Runner Diagnostic run 50343404938 (job 155301622694) failed with an empty steps list.
- Go CI run 50343405164 (job 155301624202) failed with an empty steps list.
- Neither job executed test steps. gofmt, focused VM tests, and go test ./... remain unverified; no pass is claimed.
