# Increment 1193 — Nested Stopped cleanup preserves the live outer scope

- Branch: `main`
- Status: Test implementation complete; runtime validation pending
- Goal: verify the intermediate execution-stack state immediately after an inner `stop` is caught by its nearest `stopped` scope, while an outer `stopped` scope is still active.
- [x] Inspect existing nested Repeat/Loop/Stopped integration coverage and identify the missing intermediate-state assertion.
- [x] Archive this incremental plan before editing tests.
- [x] Add one consolidated VM integration test with nested Stopped scopes and an observer operator in the outer body.
- [x] At the observer, assert exactly the outer Stopped marker remains; verify the inner marker and discarded inner pending work are absent.
- [x] Verify the inner true result and outer normal-completion false result are both preserved in order.
- [x] Keep the test in `vm/vm_test.go`; no new test file.
- [x] Review the diff: identity-based outer marker assertion, discarded inner work check, and pending outer continuation check.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; local clone attempt failed because the environment cannot resolve github.com, so runtime validation remains unexecuted.
- [x] Inspect CI for code commit `847dfe68933994a3e5cff9975bd1aea7ef6b0461`: Go CI Run `50549783697` (#3298) is Pending with zero jobs and no logs/test output.

## Scope

Test-only regression coverage for the transient nested-scope cleanup boundary. Existing broad control-flow tests remain unchanged.

## Completion criteria

The observer runs after the inner Stopped scope catches stop but before the outer Stopped scope completes. It sees only the outer active marker and no discarded inner work. Final operands prove inner stop returned true and outer normal completion returned false.

## Delivery status

- [x] Test coverage committed in the existing `vm/vm_test.go`.
- [ ] Local formatting and Go tests pending; no pass is claimed.
- [x] CI inspected: Go CI Run `50549783697` (#3298) is Pending with zero jobs and no logs; runtime validation remains pending.
