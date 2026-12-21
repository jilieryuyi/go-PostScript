# Increment 1835 — BytesAvailable negative capability values

## Goal
Pin down the unknown-count contract when both optional Reader count interfaces return negative values and no wrapper pushback byte exists.

## Changes
- Extend the existing BytesAvailable capability test with a case where Len returns -1 and Buffered returns -2.
- Assert the API returns -1 with no error, preserving the unknown sentinel rather than exposing a negative implementation-specific count.
- No production change and no new test file.

## Progress
- [x] Add regression coverage to object/object_test.go.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: test committed; validation pending.
