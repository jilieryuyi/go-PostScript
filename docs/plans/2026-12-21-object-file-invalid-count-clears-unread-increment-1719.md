# Increment 1719 — invalidate unread state after invalid reader counts

## Problem
The ordinary File.Read path returned an error when the host reader supplied a negative or oversized byte count, but did not clear canUnread. A prior successful read could therefore remain eligible for UnreadByte across an intervening failed read.

## Changes
- Clear canUnread before returning an invalid-reader-count contract error in the ordinary read path.
- Add a regression subtest to TestFileValidatesHostReaderAndWriterCounts in object/object_test.go.
- Reuse the existing object test file and contractReader helper.

## Acceptance
- [x] Fix stale UnreadByte eligibility after an invalid ordinary read.
- [x] Add regression coverage after a successful read followed by an invalid count.
- [x] Keep tests consolidated; no new test source file.
- [ ] gofmt and focused tests.
- [ ] Full tests, race, configured fuzz, Vet, and Lexer/Parser acceptance.
- [ ] Hosted CI reconciliation and fixes.

## Status
Implementation committed to main; validation and hosted CI pending.
