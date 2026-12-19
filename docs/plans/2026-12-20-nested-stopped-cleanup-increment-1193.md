# Increment 1193 — Nested Stopped cleanup preserves the live outer scope

- Branch: `main`
- Status: In progress
- Goal: verify the intermediate execution-stack state immediately after an inner `stop` is caught by its nearest `stopped` scope, while an outer `stopped` scope is still active.
- [x] Inspect existing nested Repeat/Loop/Stopped integration coverage and identify the missing intermediate-state assertion.
- [x] Archive this incremental plan before editing tests.
- [ ] Add one consolidated VM integration test with nested Stopped scopes and an observer operator in the outer body.
- [ ] At the observer, assert exactly the outer Stopped marker remains; verify the inner marker and discarded inner pending work are absent.
- [ ] Verify the inner true result and outer normal-completion false result are both preserved in order.
- [ ] Keep the test in `vm/vm_test.go`; do not add a new test file.
- [ ] Review the diff and test fixture for identity-based assertions and stack-order correctness.
- [ ] Run gofmt, focused VM tests, and `go test ./...` if a runnable checkout is available; otherwise report runtime validation as unexecuted.
- [ ] Inspect CI run/jobs/logs for the code commit and update all development records.

## Scope

Test-only regression coverage for the transient nested-scope cleanup boundary. Existing broad control-flow tests remain unchanged.

## Completion criteria

The observer runs after the inner Stopped scope catches stop but before the outer Stopped scope completes. It sees only the outer active marker and no discarded inner work. Final operands prove inner stop returned true and outer normal completion returned false.

## Delivery status

- [ ] Test coverage pending.
- [ ] Local formatting and Go tests pending; no pass is claimed.
- [ ] CI validation pending.
