# Increment 1609 — ReadWrite flush failure preserves input state

## Goal
Verify that a ReadWrite File does not mutate its input-side state when flushing the output side fails before input discard is attempted.

## Scope
- Use a writer whose Flush returns a sentinel error.
- Queue one wrapper-level unread input byte.
- Verify input Discard is not called after the writer flush fails.
- Verify the queued byte remains readable.
- Keep regression coverage in object/object_test.go.

## Acceptance
- [x] Output flush error is propagated.
- [x] Input discard is not attempted after output flush failure.
- [x] Wrapper pushback remains readable after the failed ReadWrite Flush.
- [x] Test reuses existing helpers in object/object_test.go.
- [ ] Hosted CI: gofmt, full tests, race, fuzz targets, vet, and Lexer/Parser 100% statement coverage.

## Commits
- `ba70377`: cover ReadWrite flush failure input-state preservation.
