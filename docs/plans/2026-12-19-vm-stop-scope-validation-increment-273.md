# Increment 273 — stop scope validation precedence

## Goal
Make `stop` report an invalid control transfer when no enclosing `stopped` scope exists, even when the operand stack is full. Preserve both stacks on this rejected operation.

## Audit findings
- `operatorStop` previously checked operand result capacity before checking whether a `stopped` marker existed.
- Consequently, `stop` outside `stopped` could report `ErrStackOverflow` instead of the more fundamental missing-scope error when the operand stack was full.
- The existing valid-scope overflow test already verifies that a real stopped marker and the operand are preserved when the boolean result cannot be pushed.

## Scope and checklist
- [x] Add a non-mutating execution-stack marker query.
- [x] Validate the nearest required stopped scope before checking result capacity.
- [x] Preserve the existing valid-scope overflow behavior: capacity failure must not remove the stopped marker or alter operands.
- [x] Add a regression test for `stop` outside `stopped` with a full operand stack; assert the scope error takes precedence and both stacks remain unchanged.
- [x] Keep all related tests in existing `vm/vm_test.go`; no new test file.
- [x] Archive this increment and update cumulative development records.
- [ ] Run gofmt and focused VM tests.
- [ ] Run `go test ./...`.
- [ ] Inspect CI job steps and record whether tests actually executed.

## Validation policy
Do not claim tests passed unless commands actually ran. CI runner failures with empty job-step lists are infrastructure failures and do not block the next increment.


## CI validation record
- Test commit: `8c737165da3ee464d371914e7a16f3b60754e551`.
- Runner Diagnostic run `50344158627` (job `155304272900`) failed with `steps=null` and no log URL.
- Go CI run `50344158456` (job `155304272525`) failed with `steps=null` and no log URL.
- Neither job exposed executed steps; gofmt, focused VM tests, and `go test ./...` remain unverified. No pass is claimed.
