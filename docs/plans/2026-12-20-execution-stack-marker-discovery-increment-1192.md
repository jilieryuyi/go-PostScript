# Increment 1192 — Execution stack marker discovery semantics

- Branch: `main`
- Status: Test implementation complete; runtime validation pending
- Goal: strengthen regression coverage for `ExecutionStack.hasMarker` so nested scope discovery is exact, ignores malformed/non-marker values, and never mutates pending work.
- [x] Review existing marker cleanup and discovery tests in `vm/vm_test.go`.
- [x] Confirm missing-scope cleanup and nil marker payload are already covered; avoid duplicating those cases.
- [x] Archive this incremental plan before editing tests.
- [x] Add a focused test for `hasMarker` across Repeat, Loop, Stopped, unknown-kind, nil-marker, and non-marker objects carrying marker-like payloads.
- [x] Assert lookup matches the exact stored marker kind; a malformed-only stack cannot report a supported Repeat, Loop, or Stopped scope.
- [x] Snapshot the full backing array and assert discovery is read-only.
- [x] Keep all coverage in `vm/vm_test.go`; no new test file.
- [x] Review diff: malformed marker-like values are isolated in a separate stack so valid markers cannot mask false positives.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; no local Go checkout/runtime is available through this connection, so runtime tests remain unexecuted.
- [x] Inspect CI: Go CI Run `50549503993` (#3297) targets code commit `4a93eed24906d1c3ffda014d4d3c8548088745f2`; it is Pending with zero jobs and no logs/test output.

## Scope

Test-only hardening of the execution stack marker-discovery helper. Existing cleanup, missing-marker, and nil-payload cases are retained without duplication.

## Completion criteria

The test proves exact-kind discovery, rejection of malformed/non-marker values, and zero mutation of stack backing storage. All tests remain grouped in `vm/vm_test.go`; runtime and CI validation are reported separately.

## Delivery status

- [x] Test coverage committed in the existing `vm/vm_test.go`.
- [ ] Local formatting and Go test execution pending; no pass is claimed.
- [x] CI inspected: Go CI Run `50549503993` (#3297) is Pending with zero jobs and no logs. Runtime validation remains pending.
