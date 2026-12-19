# Increment 1191 — Execution marker validation and atomic rejection

- Branch: `main`
- Status: In progress
- Goal: make the existing procedure-scope test explicitly cover every invalid marker state rejected by `validateExecutionMarker`, and prove rejection leaves pending execution work unchanged.
- [x] Inspect `validateExecutionMarker` and `pushProcedureScope` in `vm/execution.go`.
- [x] Confirm validation runs before capacity reservation and stack mutation.
- [x] Archive this incremental plan before editing tests.
- [ ] Add table-driven subtests to the existing `TestPushProcedureScopeCommitsBodyAndMarkerAtomically` in `vm/vm_test.go` for nil marker, unknown marker kind, zero/negative repeat count, and non-procedure payload.
- [ ] For each invalid marker, seed the stack with sentinel work and verify the expected error plus exact stack preservation.
- [ ] Keep all coverage in `vm/vm_test.go`; do not add a test file.
- [ ] Review diff and test cases for closure capture / aliasing mistakes.
- [ ] Run gofmt, focused VM tests, and `go test ./...` if a runnable checkout is available; otherwise record that runtime tests remain unexecuted.
- [ ] Inspect CI run/jobs/logs for the new code commit and record pending/failure/success accurately.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

## Scope

Test-only hardening for execution marker validation. Production logic already validates the marker before mutating the stack; this increment makes that contract explicit and regression-protected.

## Completion criteria

Every currently invalid marker shape is rejected before stack mutation, sentinel work remains byte-for-byte/deep-equal unchanged, all related tests stay in the consolidated VM test file, and runtime/CI status is reported separately.

## Delivery status

- [ ] Test coverage pending.
- [ ] Local formatting and Go test execution pending; no pass is claimed.
- [ ] CI validation pending.
