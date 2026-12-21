# Increment 1842 — preserve deferred errors after larger-buffer pushback

## Goal
Ensure a wrapper-level pushed-back byte is returned alone when a deferred reader error is pending, even when the caller supplies a larger destination buffer.

## Changes
- Reuse dataAndErrorReader and object/object_test.go.
- Read one byte together with a one-shot non-EOF error.
- Unread the byte, then read with a larger buffer and assert only the pushed-back byte is returned.
- Verify the deferred error is still delivered on the following call and the reader's subsequent result remains observable.
- No production change and no additional test file.

## Progress
- [x] Add the regression to object/object_test.go.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: regression committed; validation pending.
