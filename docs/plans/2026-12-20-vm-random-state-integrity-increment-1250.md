# Increment 1250 — VM random-state integrity and failed-execution rollback

Date: 2026-12-20
Branch: `main`

## Evidence
- `ExecutionContext` owns a private `randomState` used by the standard `rand`, `srand`, and `rrand` operators.
- `Execute` snapshots and validates stack identities, permanent dictionary metadata, execution budget, and context identity, but it currently neither snapshots nor validates `randomState`.
- A registered extension callback can therefore mutate the PRNG state without an integrity error. In addition, an execution that advances the generator and later fails leaves the PRNG advanced while dictionary scopes are rolled back.
- Random-state changes performed by successful standard random operators are legitimate runtime effects and must persist on successful Execute.

## Tasks
- [x] Archive the plan before source/test changes.
- [x] Snapshot the PRNG state at Execute entry.
- [x] Detect and reject callback mutation of PRNG state, restoring the pre-callback and entry state on failure.
- [x] Restore the entry PRNG state when Execute fails or panics; preserve it on successful Execute.
- [x] Add grouped regressions in existing `vm/vm_test.go` for callback tampering, failed-execution rollback after rand, and successful rand persistence.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet where execution is available.
- [x] Inspect Actions and commit status: no workflow run and no combined status checks are visible for test commit `3a306af91c5195cca84ee2aed0e96ddb450e9c6a`.
- [x] Incrementally update development plan, status, and this archive.

## Validation
- Source commit: `54177dcf4b819d69465166b5c78bbe7f54f82a10` (`fix(vm): protect random state across failed execution`).
- Regression test commit: `3a306af91c5195cca84ee2aed0e96ddb450e9c6a` (`test(vm): cover random state rollback and integrity`).
- No workflow run or combined status checks are visible for the final test commit.
- Local gofmt, focused VM tests, full tests, race, fuzz, and vet remain unverified; no pass is claimed.
