# Increment 2313 — Shared ReadWrite Flush no-progress recovery

## Scope
Cover recovery when a shared ReadWrite endpoint successfully publishes staged output, but the subsequent input-drain phase reaches the 100-consecutive-empty-read limit.

## Audit
- Shared writer Flush is performed before input draining.
- The shared endpoint publishes staged bytes before returning from its Flush implementation.
- Input draining can independently fail with io.ErrNoProgress.
- Existing tests covered writer Flush errors and successful shared input draining, but not retrying after the input-drain no-progress failure.

## Changes
- [x] Extend the existing shared Flush test helper with scripted empty reads.
- [x] Add a regression in the existing object/object_test.go shared Flush test group.
- [x] Verify published bytes remain available after the first Flush returns io.ErrNoProgress.
- [x] Verify a retry drains the shared input and leaves the file open with stable EOF.
- [x] Keep the regression in the existing Object test file; no new test file.
- [ ] Run focused shared Flush tests and go test ./object -count=1.
- [ ] Run go test ./... -count=1 -v -timeout 10s.
- [x] Ignore CI results per project instruction.

## Validation
- Source changes committed; local Go test execution remains pending.
- No production change was made because the audited state transition is expected to preserve published bytes and permit retry.
