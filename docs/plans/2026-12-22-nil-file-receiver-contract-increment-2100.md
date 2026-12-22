# Increment 2100 — nil File receiver contract

## Scope
Lock down the public File API's behavior when invoked through a nil `*File` receiver.

## Changes
- Add one grouped regression to the existing `object/object_test.go`.
- Cover Access, CanRead, CanWrite, IsClosed, Read, Write, BytesAvailable, UnreadByte, Flush, and Close.
- Assert query methods return their documented safe zero/terminal values and I/O/lifecycle methods return errors without panicking.
- No production change unless the test demonstrates inconsistent nil-receiver behavior; no new test file.

## Validation
- [x] Plan archived before implementation.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [x] Ignore hosted CI results per user instruction.

## Status
Plan recorded; implementation pending.
