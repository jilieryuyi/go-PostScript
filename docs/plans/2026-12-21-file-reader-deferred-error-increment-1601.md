# Increment 1601 — preserve reader errors after partial data

## Goal
Make the runtime file wrapper honor the `io.Reader` contract when a reader returns both bytes and a non-nil error. Stream operators must consume the returned bytes without losing a one-shot error that belongs to the next read.

## Scope
- Retain a reader error returned alongside data and surface it on the next `File.Read` call.
- Ensure a pushed-back byte is delivered before the deferred error.
- Record EOF immediately even when the reader returns final data and `io.EOF` together, so `bytesavailable` reports the exhausted state consistently.
- Keep the regression tests grouped in the existing `object/object_test.go`; do not add a test file.

## Acceptance
- [x] Implement deferred reader-error delivery in `object.File.Read`.
- [x] Preserve deferred errors across `UnreadByte` round trips.
- [x] Track EOF when returned with final data, while still reporting one pushed-back byte as immediately available.
- [x] Add grouped tests for data plus non-EOF error, pushback ordering, and data plus EOF.
- [ ] Hosted CI: gofmt, full tests, race, fuzz targets, vet, and Lexer/Parser 100% statement coverage.
- [ ] Repair any CI failures and re-run against the latest `main` commit.

## Commits
- `d5bfcfd`: initial deferred reader-error handling.
- `0561c3e`: EOF-state follow-up.
- `0bc90f1`: grouped regression tests.
