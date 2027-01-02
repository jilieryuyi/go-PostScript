# Increment 585 — repeat procedure re-snapshot per iteration

- Date: 2026-12-19
- Branch: `main`
- [x] Archive the incremental plan before implementation.
- [x] Add a regression to existing `vm/vm_test.go` for a mutable procedure executed by `repeat`.
- [x] Mutate a later procedure child during the first iteration.
- [x] Verify the first iteration executes its already-scheduled snapshot, while the next iteration schedules from the updated procedure body.
- [x] Verify exact operand result order, repeat count, and empty execution stack.
- [x] Keep tests grouped in the existing VM test file; no new test file.
- [ ] Local gofmt and Go tests were not executed in this environment; no test pass is claimed.
- [x] CI checked after test commit: commit status `pending`, `total_count=0`; no workflow runs/status checks visible yet.

- Test commit: `a113cc55eb7d8a57bf95d4e2dd6c41715d72c9d1`.
