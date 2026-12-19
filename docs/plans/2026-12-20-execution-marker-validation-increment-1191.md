# Increment 1191 — Execution marker validation and atomic rejection

- Branch: `main`
- Status: In progress
- Goal: make the existing procedure-scope test explicitly cover every invalid marker state rejected by `validateExecutionMarker`, and prove rejection leaves pending execution work unchanged.
- [x] Inspect `validateExecutionMarker` and `pushProcedureScope` in `vm/execution.go`.
- [x] Confirm validation runs before capacity reservation and stack mutation.
- [x] Archive this incremental plan before editing tests.
- [x] Add table-driven subtests to the existing `TestPushProcedureScopeCommitsBodyAndMarkerAtomically` in `vm/vm_test.go` for nil marker, unknown marker kind, zero/negative repeat count, and non-procedure payload.
- [x] For each invalid marker, seed the stack with sentinel work and verify rejection plus exact stack preservation.
- [x] Keep all coverage in `vm/vm_test.go`; no new test file.
- [x] Review the commit diff; subtests are synchronous and each case constructs its own stack and marker.
- [ ] Run gofmt, focused VM tests, and `go test ./...` if a runnable checkout is available; otherwise record that runtime tests remain unexecuted.
- [x] Inspect CI for code commit `05d02998c3a5a581dc90198ae7344bd972ccaa6c`: Go CI Run `50549287651` (#3295) was created for this code commit and is Pending with zero jobs and no logs; no CI pass is claimed.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

## Scope

Test-only hardening for execution marker validation. Production logic already validates the marker before mutating the stack; this increment makes that contract explicit and regression-protected.

## Completion criteria

Every currently invalid marker shape is rejected before stack mutation, sentinel work remains byte-for-byte/deep-equal unchanged, all related tests stay in the consolidated VM test file, and runtime/CI status is reported separately.

## Delivery status

- [x] Test coverage committed in the existing `vm/vm_test.go`.
- [ ] Local formatting and Go test execution pending; no pass is claimed.
- [x] CI inspected: Go CI Run `50549287651` (#3295) is Pending with zero jobs and no logs. Runtime validation remains pending.
