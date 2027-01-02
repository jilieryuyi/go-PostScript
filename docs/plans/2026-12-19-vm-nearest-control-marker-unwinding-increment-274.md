# Increment 274 — centralize nearest control-marker unwinding

## Goal
Unify control-marker removal so `exit` and `stop` use one implementation for nearest-scope unwinding, and prove that nested scopes are removed without leaking references or disturbing outer scopes.

## Audit findings
- `operatorExit` and `ExecutionStack.removeThroughMarker` each implemented their own backward scan and backing-slot clearing.
- Duplicated mutation logic risks future semantic drift between loop/repeat exit and stopped interruption.
- `stop` already delegates to `removeThroughMarker`; `exit` can use the same primitive with the accepted marker kinds `loop` and `repeat`.

## Scope and checklist
- [x] Add `removeNearestMarker(kinds ...executionMarkerKind)`, returning the actual matched kind and whether removal occurred.
- [x] Clear every discarded backing slot before truncating the execution stack.
- [x] Delegate `removeThroughMarker` to the shared primitive.
- [x] Refactor `operatorExit` to remove the nearest loop/repeat marker through the shared primitive.
- [x] Add tests proving nearest matching scope wins, outer scope remains intact, discarded backing slots are zeroed, and missing-scope lookup is non-mutating.
- [x] Keep all tests in existing `vm/vm_test.go`; no new test file.
- [x] Archive this increment and update cumulative development records.
- [ ] Run gofmt and focused VM tests.
- [ ] Run `go test ./...`.
- [ ] Inspect CI job steps and record whether test commands actually executed.

## Validation policy
Do not claim tests passed unless commands actually ran. CI runner failures with empty job-step lists are infrastructure failures and do not block subsequent increments.


## CI validation record
- Test commit: `f43a322d2265bf7d472dcf3563ed673adcfa0889`.
- Go CI run `50344491005` (job `155305403629`) failed with `steps=null` and no log URL.
- Runner Diagnostic run `50344490912` (job `155305397530`) failed with `steps=null` and no log URL.
- Neither job exposed executed steps; gofmt, focused VM tests, and `go test ./...` remain unverified. No pass is claimed.
