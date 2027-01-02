# Increment 1843 — preserve deferred EOF after larger-buffer pushback

## Goal
Lock down the ordering between a wrapper-level unread byte and a deferred EOF when the next caller supplies a buffer larger than one byte.

## Changes
- Reuse deferredErrorLenReader and object/object_test.go.
- Read the final byte together with io.EOF, then UnreadByte it.
- Verify BytesAvailable reports the pushed-back byte despite the EOF latch.
- Verify a larger-buffer Read returns only the pushed-back byte, the deferred EOF remains pending, and subsequent reads observe stable EOF.
- No production change and no additional test file.

## Progress
- [x] Add regression to object/object_test.go.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: regression committed; validation pending.
