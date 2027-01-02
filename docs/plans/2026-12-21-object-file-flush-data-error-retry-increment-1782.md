# Increment 1782 — Retry input Flush after data-plus-error reads

## Goal
Harden the readable-file `Flush` state machine when the underlying reader returns bytes and a non-EOF error in the same call. A failed drain must remain retryable; a later successful drain must reach EOF without closing the file.

## Scope
- Add a regression using the existing `sequenceFileReader` helper.
- Verify the first Flush reports the original reader error after consuming the returned bytes.
- Verify retry continues draining the remaining stream, observes EOF, and leaves the file open.
- Keep the test in `object/object_test.go`; do not add a new test file or helper.
- Run focused/full tests, race, configured fuzz, Vet, formatting, coverage, and hosted CI; repair any failures without stopping subsequent work.

## Progress
- [x] Review `File.Flush` behavior and existing transient-reader-error coverage.
- [x] Add `TestFileFlushRetriesAfterReaderReturnsDataAndError`.
- [ ] Run local validation gates (not available through the current GitHub-only editing path).
- [ ] Monitor hosted CI and repair any evidenced failure.

Status: implementation committed; validation pending.
Source commit: b79ab2b5238a30c1a1644a55a6c33206f431e15f.
