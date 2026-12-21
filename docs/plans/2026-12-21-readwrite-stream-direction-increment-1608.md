# Increment 1608 — ReadWrite stream direction changes

## Goal
Lock down FileReadWrite behavior when callers alternate reads and writes, especially the distinction between invalidating the ability to unread a newly consumed byte and preserving a byte already queued for pushback.

## Scope
- Exercise a shared in-memory reader/writer endpoint.
- Verify Write invalidates UnreadByte eligibility for the last consumed byte.
- Verify Write does not discard an already queued wrapper pushback byte.
- Verify subsequent reads preserve stream ordering around appended output.
- Keep coverage in object/object_test.go.

## Acceptance
- [x] Read -> Write -> UnreadByte is rejected.
- [x] Read -> UnreadByte -> Write -> Read still returns the queued byte.
- [x] Remaining stream bytes are read in order after the direction change.
- [x] Both regressions share one test function in object/object_test.go.
- [ ] Hosted CI: gofmt, full tests, race, fuzz targets, vet, and Lexer/Parser 100% statement coverage.

## Commits
- `a3190c3`: cover ReadWrite stream direction changes.
