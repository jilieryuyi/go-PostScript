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
- [ ] Snapshot the PRNG state at Execute entry.
- [ ] Detect and reject callback mutation of PRNG state, restoring the entry state.
- [ ] Restore the entry PRNG state when Execute fails or panics; preserve it on successful Execute.
- [ ] Add grouped regressions in existing `vm/vm_test.go` for callback tampering, failed-execution rollback after rand, and successful rand persistence.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet where execution is available.
- [ ] Inspect Actions and commit status; distinguish no-run/cancelled from executed tests.
- [ ] Incrementally update development plan, status, and this archive.

## Validation
- No local test execution result is assumed at planning time.
