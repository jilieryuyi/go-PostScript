# Increment 277 — repeat/stopped scheduling overflow atomicity

## Goal
Close the remaining capacity-boundary test gap for control operators. When a repeat or stopped procedure cannot fit on the execution stack, the operator must fail before consuming any operand or leaving a partial marker/procedure scope.

## Audit findings
- Existing tests cover exact-capacity scheduling for repeat and stopped, and one-below capacity for loop.
- There was no corresponding one-below-capacity regression test for repeat and stopped.
- Both operators currently perform a capacity preflight before popping operands; this invariant should be locked down by tests.

## Scope and checklist
- [x] Add a table-driven test for repeat and stopped with a procedure requiring three execution slots and a two-slot execution stack.
- [x] Assert `ErrStackOverflow` is returned.
- [x] Assert all operator operands remain unchanged and in their original order.
- [x] Assert no partial execution scope or marker remains on the execution stack.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [x] Archive this increment and update cumulative development records.
- [ ] Run gofmt, focused VM tests, and `go test ./...`.
- [ ] Inspect CI job steps and record whether test commands actually executed.

## Validation policy
Do not claim tests passed unless commands actually ran. CI runner failures with empty job-step lists are infrastructure failures and do not block subsequent increments.


## CI validation record
- Test commit: `d43cba664088d77e450a9ff8bcb3fe19ed7a0391`.
- Go CI run `50345469813` (job `155308772555`) and Runner Diagnostic run `50345469924` (job `155308771842`) both failed with `steps=null` and no job log URLs.
- Neither job exposed executed steps; gofmt, focused VM tests, and `go test ./...` remain unverified. No pass is claimed.
