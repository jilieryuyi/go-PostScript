# Increment 1746 — shared partial-write Flush discard and recovery

## Goal
Exercise PostScript flushfile semantics when a shared ReadWrite endpoint has accepted a partial write with an error. Flush should discard the currently readable accepted prefix, reach EOF, and leave the file open; after the endpoint recovers, a retry of only the unwritten suffix should reopen readable input without resurrecting discarded bytes.

## Tasks
- [x] Add regression beside the existing partial shared-write tests in object/object_test.go.
- [x] Assert partial Write count and underlying error.
- [x] Call File.Flush and verify accepted prefix is discarded, EOF is stable, and File remains open.
- [x] Recover the endpoint and retry only the unwritten suffix.
- [x] Verify only the retried suffix is readable and EOF follows.
- [ ] Run formatting, focused/full tests, race, configured fuzz, Vet, coverage gates; monitor CI and remediate evidenced failures.

## Constraints
- Directly on main; reuse partialWriteSharedStream and object/object_test.go.
- No new test file; change production code only if the regression exposes a defect.

## Acceptance
Flush after a partial shared write discards the accepted readable prefix as input, but does not close or poison the shared File; a later successful suffix retry is readable exactly once.
