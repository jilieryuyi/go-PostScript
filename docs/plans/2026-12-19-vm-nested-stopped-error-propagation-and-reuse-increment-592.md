# Increment 592 — nested Stopped error propagation and interpreter reuse

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing Stopped error, execution-stack cleanup, and interpreter-reuse regressions.
- [ ] Add one regression to `vm/vm_test.go` for an undefined-name error inside an inner Stopped nested within an outer Stopped.
- [ ] Assert the error propagates instead of either scope manufacturing a boolean completion result.
- [ ] Assert side effects before the error remain, later inner/outer instructions do not run, and execution markers/references are cleared.
- [ ] Assert the prior context execution stack is restored and the interpreter can execute a subsequent program.
- [ ] Update this plan and all root/docs development plan, status, and log files.
- [ ] Record CI state; CI failure or absence does not block progress.
- [ ] Do not claim local tests or formatting passed unless actually run.
