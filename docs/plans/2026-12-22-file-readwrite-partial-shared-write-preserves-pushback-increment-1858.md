# Increment 1858 — partial shared Write error preserves pushed-back input

## Goal
Verify a shared ReadWrite endpoint that accepts some bytes and returns an error after EOF preserves an existing wrapper-level UnreadByte ahead of the newly appended bytes.

## Coverage
- Reuse `sharedPartialWriteErrorStream` and `object/object_test.go`.
- Read the final original byte, observe EOF, then call UnreadByte.
- Perform a partial shared Write that appends one byte and returns a sentinel error.
- Assert the original write error and accepted byte count are returned, EOF is invalidated, and the pushback byte remains queued.
- Assert BytesAvailable counts both the pushed-back byte and appended byte.
- Read the combined sequence exactly once, then verify stable EOF and open-file state.
- Keep all related tests in object/object_test.go; no new fixture unless required.

## Progress
- [x] Add regression for pushback + EOF + partial shared Write with error in `object/object_test.go`.
- [x] Verify accepted byte count/error, retained pushback, combined availability, exact-once `ab` delivery, stable EOF, and open-file state.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures without stopping development.

Status: planned; implementation pending.
