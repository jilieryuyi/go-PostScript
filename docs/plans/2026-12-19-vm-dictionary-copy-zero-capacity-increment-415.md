# Increment 415 — VM Dictionary Copy zero-capacity boundaries

## Goal
Lock down Dictionary Copy behavior at the minimum legal capacity boundary: an empty zero-capacity destination must accept an empty source, while any source entry must be rejected atomically.

## Audit
- Existing coverage verifies empty-source preservation for a non-empty destination, capacity overflow, same-stack retry, and destination/result identity.
- The exact zero-capacity-to-zero-capacity success path and first-entry overflow into a zero-capacity destination were not explicit.
- Dictionary.CopyFrom preflights the complete candidate entry count before mutation; this increment adds regression coverage without changing production behavior.

## Changes
- Extend TestDictionaryCopyOperatorReplacesAndReturnsDestination in vm/vm_test.go.
- Cover empty source -> empty destination where both capacities are zero; assert success, original destination result identity, and unchanged zero lengths/capacities.
- Cover one-entry source -> zero-capacity destination; assert failure preserves the full operand stack, source entries, and empty destination.
- Reuse the existing VM test file; no production code changes and no new test file.

## Checklist
- [x] Audit existing empty-source and capacity-overflow coverage.
- [x] Cover zero-capacity empty-to-empty success.
- [x] Cover first-entry overflow into a zero-capacity destination.
- [x] Assert result identity and failure atomicity for operands/source/destination.
- [x] Keep tests in vm/vm_test.go; no new test file.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused VM tests, and go test ./...; execution remains unverified.
- [ ] Inspect push CI after the test commit; CI/Runner failures remain non-blocking.

## Validation targets
- Empty zero-capacity Copy succeeds and returns the original destination.
- A non-empty source cannot be copied into a zero-capacity destination.
- Failed Copy leaves operands, source entries, and destination entries unchanged.
