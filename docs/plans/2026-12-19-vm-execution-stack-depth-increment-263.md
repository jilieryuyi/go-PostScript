# Increment 263 — execution stack depth inspection

## Goal
Expose the current pending execution-stack depth through the standard PostScript VM operator `countexecstack`.

## Findings
- `ExecutionStack.Len()` already reports the number of pending execution objects.
- `ExecutionContext.ExecutionStack` is attached by the interpreter during execution and restored afterward.
- Direct operator execution without an attached execution stack must return an explicit error rather than inventing a depth.

## Scope
- Register and implement `countexecstack` using the existing execution-stack API.
- Preserve the operand stack if the execution stack is unavailable or the result cannot be pushed.
- Add regression tests to the existing `vm/vm_test.go` for depth, missing execution stack, and operand overflow.
- Do not create a new test file; keep VM tests together.
- Archive this increment in the cumulative plan, status, and development log.

## Checklist
- [x] Inspect execution-stack lifecycle and depth API.
- [x] Implement and register `countexecstack`.
- [x] Add consolidated VM regression coverage.
- [x] Archive the incremental plan and update cumulative records.
- [ ] Run gofmt and focused VM tests.
- [ ] Run `go test ./...`.

## Validation
The previous increment's CI runner failed before executing any steps. CI is non-blocking, but formatting and tests must not be marked passed without actual command output.


## CI validation record
- Test commit: `9c0e6efeaf3ce920b839e61a264724141c5f23bd`.
- Go CI run `50339966705` (job `155289590980`) failed with an empty steps list.
- Runner Diagnostic run `50339967057` (job `155289590614`) failed with an empty steps list.
- No Go test command ran in either job. gofmt, focused VM tests, and `go test ./...` remain unverified; no pass is claimed. CI runner failures are non-blocking.
