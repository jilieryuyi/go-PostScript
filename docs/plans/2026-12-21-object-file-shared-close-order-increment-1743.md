# Increment 1743 — shared endpoint Close ordering and error aggregation

## Goal
Exercise File.Close when reader, writer, and closer are the same ReadWrite endpoint. Confirm output Flush runs before Close, Close is still attempted after Flush fails, and both errors remain discoverable.

## Tasks
- [ ] Extend sharedFlushAppendStream with Close tracking and a configurable close error.
- [ ] Add a focused subtest to the existing File Close test group.
- [ ] Verify Flush publishes staged bytes before endpoint Close observes the resource.
- [ ] Verify both Flush and Close errors are returned via errors.Is, the file becomes terminally closed, and repeated Close is a no-op.
- [ ] Verify Close does not read/drain the shared input.
- [ ] Run formatting, focused/full tests, race, configured fuzz, Vet, coverage gates; monitor CI and remediate evidenced failures.

## Constraints
- Directly on main; reuse object/object_test.go; no new test file.
- No production change unless the test exposes a defect.

## Acceptance
A shared ReadWrite endpoint is flushed exactly once before its underlying Close; both failures are preserved and resource closure remains terminal/idempotent.
