# Increment 592 — nested Stopped error propagation and interpreter reuse

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing Stopped error, execution-stack cleanup, and interpreter-reuse regressions.
- [x] Add one regression to `vm/vm_test.go` for an undefined-name error inside an inner Stopped nested within an outer Stopped.
- [x] Assert the error propagates instead of either scope manufacturing a boolean completion result.
- [x] Assert side effects before the error remain, later inner/outer instructions do not run, and execution markers/references are cleared.
- [x] Assert the prior context execution stack is restored and the interpreter can execute a subsequent program.
- [ ] Update this plan and all root/docs development plan, status, and log files.
- [x] CI checked after test commit: no workflow runs visible; commit status `pending`, `total_count=0`.
- [x] Local gofmt and Go tests were not executed; no pass is claimed.

- Test commit: `78e5841617b3bfbeda8ca9c6a10b370cda124413`.
