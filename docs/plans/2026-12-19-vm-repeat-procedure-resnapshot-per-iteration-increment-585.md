# Increment 585 — repeat procedure re-snapshot per iteration

- Date: 2026-12-19
- Branch: `main`
- [x] Archive the incremental plan before implementation.
- [ ] Add a regression to existing `vm/vm_test.go` for a mutable procedure executed by `repeat`.
- [ ] Mutate a later procedure child during the first iteration.
- [ ] Verify the first iteration executes its already-scheduled snapshot, while the next iteration schedules from the updated procedure body.
- [ ] Verify exact operand result order, repeat count, and empty execution stack.
- [ ] Keep tests grouped in the existing VM test file; no new test file.
- [ ] Run gofmt and relevant Go tests only if an executable Go environment is available; never claim unrun tests passed.
- [ ] Record CI results and diagnostics; CI failures do not block the next increment.
