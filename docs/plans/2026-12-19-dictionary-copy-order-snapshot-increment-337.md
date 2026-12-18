# Increment 337 — Dictionary Copy ordering and snapshot isolation

## Goal
Verify deterministic CopyFrom behavior for duplicate equivalent source keys, empty dictionaries, and detached Entries snapshots.

## Scope
- Extend the existing `object/object_test.go`; do not create a new test file.
- Exercise duplicate aliases in an internally assembled legacy source snapshot: first occurrence retains position/key representation, last equivalent occurrence wins the value.
- Cover empty source to empty/non-empty destinations, non-empty source to zero-capacity destination, and successful copy into a fresh destination.
- Verify mutating an Entries result (entry fields and slice length) cannot mutate the dictionary.

## Checklist
- [x] Audit CopyFrom source normalization, destination merge, and Entries snapshot behavior.
- [x] Add deterministic duplicate-source alias tests for names and integer/real keys.
- [x] Add empty-source and empty-destination capacity combinations.
- [x] Add Entries snapshot mutation isolation test.
- [x] Keep tests in existing `object/object_test.go`.
- [ ] Run gofmt, focused object tests, and `go test ./...`; runtime validation remains unverified.
- [x] Archive incremental plan and update cumulative plan/status/log.

## Validation
Test source is committed. No successful test execution is claimed without actual Go command output.

## CI follow-up

- [x] CI diagnosis: Go CI run `50369642242` (job `155392857443`) and Runner Diagnostic run `50369642356` (job `155392856617`) both failed with `steps: null` and `logs_url: null`; no Go test output is available.
- [ ] gofmt, focused object tests, and `go test ./...` remain unexecuted; validation is unverified. Runner startup failure is non-blocking.
