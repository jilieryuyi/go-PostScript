# Increment 1839 — reject UnreadByte after deferred EOF delivery

## Goal
Lock down the boundary between a byte delivered before a deferred EOF and the exhausted state after EOF itself has been observed.

## Changes
- Reuse deferredErrorLenReader and object/object_test.go.
- Read the final byte returned together with io.EOF.
- Consume the deferred EOF, assert UnreadByte is rejected, and verify subsequent reads continue returning stable EOF.
- No production change and no additional test file.

## Progress
- [x] Add the regression to object/object_test.go.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: regression committed; validation pending.
