# Increment 268 — nested control exits and interpreter recovery

## Goal
Lock down nested loop/repeat/stopped unwinding and prove that Execute cleanup releases pending object references and allows the same interpreter to be reused after an execution error.

## Audit findings
- operatorExit searches from the top for the nearest repeat/loop marker and truncates pending work through that marker.
- operatorStop removes pending work through the nearest stopped marker and pushes true.
- Execute defers ExecutionStack.Clear() and restoration of the context's previous execution-stack pointer on every return path.
- ExecutionStack.Clear zeroes every live slot before reslicing, releasing references held by pending procedures/objects.

## Scope and checklist
- [x] Audit nested exit/stop marker search and cleanup behavior.
- [x] Add nested repeat-inside-loop test: exit leaves the outer loop active, then outer exit terminates it.
- [x] Add nested stopped test: stop targets only the nearest stopped scope; outer stopped continues and completes normally.
- [x] Add execution-error cleanup test with pending procedure objects and control markers.
- [x] Verify backing-array live slots are zeroed after failure, not merely that Len becomes zero.
- [x] Verify context's prior execution-stack pointer is restored after failure and subsequent success.
- [x] Reuse the same Interpreter after an undefined-name error and verify a subsequent program executes normally.
- [x] Keep tests in existing vm/vm_test.go; no new test file and no production changes needed by this audit.
- [x] Archive plan and update cumulative development records.
- [ ] Run gofmt, focused VM tests, and go test ./....
- [ ] Inspect CI and record whether actual test steps ran.

## Validation
Do not claim tests passed unless they are executed. Previous CI runs have failed before creating job steps; such runner failures are non-blocking for continued development.


## CI validation record
- Test commit: `2bdfc733a5987c891446a9862ea7b144738cc3cf`.
- Go CI run `50342298449` (job `155297781579`) failed with an empty steps list.
- Runner Diagnostic run `50342298527` (job `155297781628`) failed with an empty steps list.
- Neither job executed test steps. gofmt, focused VM tests, and `go test ./...` remain unverified; no pass is claimed.
