# Increment 1784 — Retry ReadWrite Flush after input drain errors

## Goal
Verify the ReadWrite File.Flush ordering and retry behavior when output flushing succeeds but draining the input stream fails transiently.

## Scope
- Add a regression to object/object_test.go using sequenceFileReader, sharedFlushAppendStream, and countingFileCloser.
- Assert output Flush occurs before input draining.
- Assert an input data-plus-error result is returned without closing the file or losing retryability.
- Assert retry flushes output again, drains the remaining input through EOF, and leaves the file open with stable EOF.
- Reuse existing helpers; no new test file/helper.

## Progress
- [x] Review existing shared ReadWrite Flush retry coverage and identify missing input-drain failure case.
- [x] Add TestReadWriteFileRetriesInputDrainAfterOutputFlush.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and repair any evidenced failures.

Status: regression coverage committed; validation pending.
Source commit: 9679f989d00888727819e9e82836b0ccfacdd0c5.
