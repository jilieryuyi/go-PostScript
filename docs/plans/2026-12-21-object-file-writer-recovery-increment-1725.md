# Increment 1725 — Writer error propagation and recovery

## Scope
Audit Write partial/error behavior, Flush failure handling, retry behavior, and Close error composition.

## Findings
- Existing tests cover writer errors returned with full and partial writes, invalid write counts, zero-byte short writes, Flush error propagation, and joined Flush/Close errors.
- A failed non-terminal Flush does not close the file; callers may retry after the writer recovers.

## Changes
- Added a regression that performs a successful write, observes a Flush error, clears the writer's transient error, writes again, and successfully retries Flush.
- Verifies the file remains open, both writes are retained, and Flush is attempted exactly twice.
- Reused object/object_test.go; no new test file and no production change.

## Acceptance
- [x] Existing full/partial Write error propagation coverage audited.
- [x] Existing invalid count and short write coverage audited.
- [x] Add failed-Flush recovery and retry regression.
- [x] Existing Close error composition coverage retained.
- [ ] gofmt and focused/full tests, race, configured fuzz, Vet, and Lexer/Parser acceptance.
- [ ] Hosted CI reconciliation and fixes if needed.

## Status
Regression test committed to main; execution and CI pending.
