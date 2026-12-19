# Increment 1192 — Execution stack marker discovery semantics

- Branch: `main`
- Status: In progress
- Goal: strengthen regression coverage for `ExecutionStack.hasMarker` so nested scope discovery is exact, ignores malformed/non-marker values, and never mutates pending work.
- [x] Review existing marker cleanup and discovery tests in `vm/vm_test.go`.
- [x] Confirm missing-scope cleanup and nil marker payload are already covered; avoid duplicating those cases.
- [x] Archive this incremental plan before editing tests.
- [ ] Add a focused test for `hasMarker` across Repeat, Loop, Stopped, unknown-kind, nil-marker, and non-marker objects carrying marker-like payloads.
- [ ] Assert each lookup returns true only for the exact requested valid marker kind.
- [ ] Snapshot the full backing array and assert discovery is read-only.
- [ ] Keep all coverage in `vm/vm_test.go`; no new test file.
- [ ] Review diff for test isolation and correct marker-object kind checks.
- [ ] Run gofmt, focused VM tests, and `go test ./...` if a runnable checkout is available; otherwise state clearly that runtime tests remain unexecuted.
- [ ] Inspect CI run/jobs/logs for the code commit and update the plan/status/log incrementally.

## Scope

Test-only hardening of the execution stack marker-discovery helper. Existing cleanup, missing-marker, and nil-payload cases are retained without duplication.

## Completion criteria

The test proves exact-kind discovery, rejection of malformed/non-marker values, and zero mutation of stack backing storage. All tests remain grouped in `vm/vm_test.go`; runtime and CI validation are reported separately.

## Delivery status

- [ ] Test coverage pending.
- [ ] Local formatting and Go test execution pending; no pass is claimed.
- [ ] CI validation pending.
