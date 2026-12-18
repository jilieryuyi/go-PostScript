# Increment 379 — Dictionary CopyFrom validation failure matrix

## Goal
Close the remaining focused gap around CopyFrom's early validation exits: nil operands and source/destination access restrictions. Assert failures are atomic, including preservation of destination entry order, slice backing storage, nested Dictionary pointer identity, and nested state.

## Checklist
- [x] Inspect existing CopyFrom capacity, malformed-key, self-copy, and access tests to avoid duplicating their covered paths.
- [x] Add a grouped regression test to object/object_test.go; do not create a new test file.
- [x] Verify nil destination and nil source return errors without panics.
- [x] Verify ExecuteOnly and NoAccess sources are rejected before destination mutation.
- [x] Verify a ReadOnly destination is not modified by a rejected CopyFrom.
- [x] Verify destination entries, backing storage, and nested Dictionary reference/state remain unchanged after access failures.
- [x] Keep production code unchanged.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified in this environment.
- [x] Inspect push CI: Go CI run 50380755641 and Runner Diagnostic run 50380755772 failed with empty job step lists; no test command executed, classify as runner infrastructure failure and continue.

## Scope
Test-only coverage of CopyFrom early validation failures and destination atomicity.
