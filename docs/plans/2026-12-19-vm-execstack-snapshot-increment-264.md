# Increment 264 — execution stack snapshot operator

## Goal
Expose a stable snapshot of pending execution work through the standard VM operator `execstack`, without allowing inspection to mutate interpreter scheduling state or leak private control markers.

## Findings
- ExecutionStack stores pending work bottom-to-top in its private `values` slice.
- The VM also stores private repeat/loop/stopped control markers on that same stack; these are implementation details and must not be exposed as PostScript objects.
- OperandStack has a bounded capacity, so the complete snapshot size must be checked before pushing any values.

## Scope
- Register and implement `execstack`.
- Copy visible pending objects in bottom-to-top order, leaving the execution stack unchanged.
- Exclude private execution markers.
- Preflight operand-stack capacity to guarantee no partial copy on overflow.
- Add consolidated tests to existing `vm/vm_test.go`; do not create a new test file.
- Archive the plan, status, and log incrementally.

## Checklist
- [x] Inspect execution-stack storage order and private marker representation.
- [x] Implement and register `execstack`.
- [x] Add tests for ordering, marker isolation, non-mutating behavior, missing stack, and overflow atomicity.
- [x] Archive this plan and update cumulative development records.
- [ ] Run gofmt and focused VM tests.
- [ ] Run `go test ./...`.

## Validation
The previous increment's Go CI and Runner Diagnostic jobs failed with empty step lists. This increment's formatting and tests remain unverified until actual command output is available. CI runner failures remain non-blocking.


## CI validation record
- Test commit: `7d5b3d112173290df4c76002253685f07a717183`.
- Go CI run `50340313467` (job `155290821880`) failed with an empty steps list.
- Runner Diagnostic run `50340313418` (job `155290821379`) failed with an empty steps list.
- Neither job executed a Go test command. gofmt, focused VM tests, and `go test ./...` remain unverified; no pass is claimed. Runner failures are non-blocking.
