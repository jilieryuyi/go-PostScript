# Increment 1246 — Reconcile composite ReadOnly execution assertions

Date: 2026-12-20
Branch: `main`

## Evidence
- Increment 1245 restored the intended PostScript semantics: ReadOnly composites permit reading and execution but reject writes; ExecuteOnly permits execution but not reading; NoAccess permits neither.
- The consolidated `object/object_test.go` still contains a stale assertion in `TestCompositeAccessCannotBeReenabled` that explicitly expects a ReadOnly array to be non-executable.
- The existing executable snapshot test now includes ReadOnly arrays, but the stale assertion contradicts it and can cause the Object package CI to fail.
- Keep the correction in the existing object module test file; do not create a new test file.

## Tasks
- [x] Archive this incremental plan before changing tests.
- [x] Correct the stale ReadOnly execution assertion for both Array and String in `object/object_test.go`.
- [x] Add a compact table-driven permission matrix asserting read/write/execute behavior for ReadWrite, ReadOnly, ExecuteOnly, and NoAccess composites.
- [x] Keep all tests in `object/object_test.go`; no new test file created.
- [ ] Run Object tests, full Go tests, race tests, and formatting; do not claim local execution if unavailable.
- [ ] Inspect the new GitHub Actions run and record job-level result/log evidence.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this archive with implementation completion status.

## Validation
- Test commit: `2bbb6a3b6f65528f35c4a655e5cb18ede19e7565` (`test(object): align composite permission matrix`).
- The prior Go CI run #3369 was pending for the Increment 1245 test commit; its only job remained queued with no steps.
- No push workflow run is currently visible for the Increment 1246 test commit.
- Local Go execution is unavailable through this GitHub connection; gofmt, `go test ./object`, `go test ./...`, race, fuzz, and vet remain unverified.
