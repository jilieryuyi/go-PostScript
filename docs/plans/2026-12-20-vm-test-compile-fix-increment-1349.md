# Increment 1349 — Fix current VM test compile regression

Date: 2026-12-20  
Branch: `main`

## Confirmed current-source defect

Inspection of the current `main` revision found invalid test declarations in `vm/vm_test.go` around the execution-scope marker assertions:

- `if got, err := stack.values[0]; ...`
- `if got, err := stack.values[1]; ...`

A slice element expression returns one value, not a value/error pair. These assertions therefore cannot compile. This is a current-source defect, independently confirmed by reading the current file, not an inference from historical run #3491.

## Changes

- Rewrote both assertions to bind the slice element as a single `object.Object` value.
- Removed the impossible `err` checks and retained the assertions for marker identity/payload and the remaining integer operand.
- Kept all VM tests in the existing consolidated `vm/vm_test.go`; no new test file was created.
- Commit: `79cb02931297d5a954613daac3827827d317a59d`.

## Incremental plan and completion

- [x] Recheck current CI #3512 and confirm it remains queued with no logs.
- [x] Inspect current `vm/vm_test.go` and `vm/execution.go` directly.
- [x] Identify invalid two-value assignment from a single slice element in current VM test source.
- [x] Fix both assertions on `main`.
- [x] Preserve module-level test aggregation.
- [ ] Confirm CI run for commit `79cb029` and inspect current-source results.
- [ ] Fix any additional current-source compile/test/vet/race failures reported by CI.
- [ ] Require full test suite, 100% Lexer/Parser statement coverage, race, fuzz, and vet before declaring validation complete.

## CI note

Run #3512 was still queued at the time of inspection. The new source commit supersedes the stalled queued validation under the workflow's `cancel-in-progress: true` policy. No CI success is claimed until the new run actually executes.
