# Increment 1840 — preserve UnreadByte ordering with multi-byte deferred errors

## Goal
Verify that a multi-byte Read returning data and a non-EOF error defers the error without losing the last-byte UnreadByte contract.

## Changes
- Reuse dataAndErrorReader and object/object_test.go.
- Read "ab" together with a one-shot error; verify the final byte remains eligible for UnreadByte.
- Replay "b" before delivering the deferred error, and verify the error remains intact through pushback consumption.
- Verify the reader's subsequent result after the one-shot error is delivered.
- No production change and no additional test file.

## Progress
- [x] Add the regression to object/object_test.go.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: regression committed; validation pending.
