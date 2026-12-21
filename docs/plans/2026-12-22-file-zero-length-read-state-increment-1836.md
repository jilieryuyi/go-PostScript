# Increment 1836 — zero-length Read preserves pending stream state

## Goal
Lock down the io.Reader zero-length-read contract for File when wrapper pushback and a deferred reader error coexist.

## Changes
- Add a regression using the existing deferredErrorLenReader fixture in object/object_test.go.
- Verify Read(nil) returns (0, nil), leaves the pushed-back byte and deferred error intact, and does not alter BytesAvailable.
- Verify normal reads still deliver pushback first, then the deferred error, then the remaining bytes.
- Keep the test in the existing object module test file; do not add a test file.

## Progress
- [x] Add the regression to object/object_test.go.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: regression committed; validation pending.
