# Increment 1744 — shared partial short-write recovery after EOF

## Goal
Verify a shared ReadWrite endpoint that has reached EOF can recover after a short write with no underlying error. File.Write must report io.ErrShortWrite, retain the successfully appended prefix as readable data, and allow the caller to retry the unwritten suffix without losing or duplicating bytes.

## Tasks
- [ ] Add a regression to the existing shared partial-write test group.
- [ ] Assert short write returns the accepted count and io.ErrShortWrite.
- [ ] Retry only the unwritten suffix and assert the final readable sequence is exact.
- [ ] Verify BytesAvailable and EOF state reflect the newly appended bytes.
- [ ] Run formatting, focused/full tests, race, configured fuzz, Vet, coverage gates; monitor CI and remediate evidenced failures.

## Constraints
- Directly on main; reuse object/object_test.go and partialWriteSharedStream.
- No new test file; no production change unless the test exposes a defect.

## Acceptance
After EOF, a partial successful append reopens the shared reader; retrying the suffix produces each byte exactly once and EOF is re-established after consumption.
