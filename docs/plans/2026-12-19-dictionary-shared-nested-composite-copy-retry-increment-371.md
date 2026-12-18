# Increment 371 — Dictionary shared nested composite CopyFrom retry

## Goal
Verify that CopyFrom preserves shared nested composite payload identity across multiple dictionary entries and across source/destination dictionaries, including a capacity failure followed by delete-and-retry recovery.

## Checklist
- [x] Inspect existing cyclic-reference, shared-array, and CopyFrom capacity tests to avoid duplicating their coverage.
- [x] Add one grouped regression test to object/object_test.go; no new test file.
- [x] Build an array and procedure that share a nested array payload.
- [x] Verify an over-capacity CopyFrom leaves destination entries/backing storage and source composite contents unchanged.
- [x] Delete a destination-only entry and retry the same merge at exact capacity.
- [x] Verify shared nested slot identity across destination array/procedure paths.
- [x] Verify mutations propagate bidirectionally between source and destination composite paths.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified.
- [x] Go CI run 50378530311 and Runner Diagnostic run 50378530250 failed before executing steps; both job step lists are empty. Classified as runner infrastructure failure, non-blocking.

## Scope
Test-only increment. No production implementation changes unless validation exposes a defect. CI runner infrastructure failures remain non-blocking.
