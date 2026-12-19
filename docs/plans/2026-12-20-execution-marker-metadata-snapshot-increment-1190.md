# Increment 1190 — Execution marker metadata snapshot ownership

- Branch: `main`
- Status: In progress
- Goal: align the consolidated VM tests with the intentional execution-marker ownership contract in `pushProcedureScope`.
- [x] Inspect `vm/execution.go` and the existing grouped test in `vm/vm_test.go`.
- [x] Identify the mismatch: scheduling copies the marker struct, while one test still requires pointer identity with the caller-owned marker.
- [x] Archive this plan before changing implementation/tests.
- [ ] Correct the existing marker assertion to require an independent scheduled marker snapshot with matching initial metadata.
- [ ] Add regression coverage proving later caller mutations to marker metadata do not mutate the scheduled marker.
- [ ] Verify the scheduled marker retains the intended shared procedure object/children backing storage.
- [ ] Keep all related cases in the existing `vm/vm_test.go`; do not create another test file.
- [ ] Run `gofmt`, focused VM tests, and `go test ./...` when a runnable environment is available.
- [ ] Inspect the new Go CI run, jobs, steps, and logs; record actual results without treating pending/empty jobs as a pass.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

## Scope

Test-contract correction and focused regression coverage for execution-marker snapshot ownership. Production code changes are not planned unless the new tests expose a defect. Related VM tests remain consolidated in `vm/vm_test.go`.

## Completion criteria

The test suite distinguishes caller-owned marker metadata from the scheduled marker snapshot, confirms procedure payload sharing as documented by the implementation, and no longer asserts the obsolete marker-pointer identity contract. Runtime validation and CI state must be reported separately.

## Delivery status

- [ ] Test correction and regression coverage pending.
- [ ] Local formatting and Go test execution pending; no pass is claimed.
- [ ] CI validation pending.
