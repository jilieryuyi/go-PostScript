# Increment 1607 — preserve deferred read errors across input flush

## Goal
Verify that input flush discards wrapper-level unread bytes without erasing a deferred error already returned alongside data by the host Reader.

## Scope
- Cover deferred non-EOF errors across Flush.
- Cover deferred EOF across Flush.
- Verify the pushed-back byte is discarded while the deferred terminal condition remains observable.
- Keep tests in object/object_test.go.

## Acceptance
- [x] Flush discards the wrapper-level pushed-back byte.
- [x] A deferred non-EOF reader error is returned by the next Read after Flush.
- [x] Deferred EOF remains observable after Flush.
- [x] Both cases use the existing dataAndErrorReader helper and existing test file.
- [ ] Hosted CI: gofmt, full tests, race, fuzz targets, vet, and Lexer/Parser 100% statement coverage.

## Commits
- `04ec49e`: cover deferred errors and EOF across input flush.
