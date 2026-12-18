# Increment 367 — Dictionary repeated CopyFrom capacity failure and recovery

## Goal
Exercise repeated over-capacity CopyFrom attempts, prove failure atomicity across retries, then prove that freeing destination capacity permits the same merge to succeed and that a later capacity failure remains atomic.

## Checklist
- [x] Audit existing CopyFrom capacity atomicity tests and Increment 366 repeated-merge coverage.
- [x] Add one grouped regression test to object/object_test.go; no new test file.
- [x] Repeat the same capacity-failing CopyFrom and assert entries, length, capacity, and backing-array identity remain unchanged.
- [x] Free a destination-only slot and retry the merge successfully at exact capacity.
- [x] Grow the source again and verify a post-recovery capacity failure is also atomic.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified.
- [x] Go CI run 50377527032 and Runner Diagnostic run 50377527003 failed before executing steps; both job step lists are empty. Classified as runner infrastructure failure, non-blocking.

## Scope
Test-only increment. No production implementation change unless test execution exposes a real defect. CI runner infrastructure failures remain non-blocking.
