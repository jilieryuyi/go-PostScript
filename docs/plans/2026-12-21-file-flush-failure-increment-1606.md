# Increment 1606 — preserve input pushback on flush failure

## Goal
Make input flush failure transactional with respect to File's wrapper-level unread byte: a host buffered-reader discard failure must not silently lose the byte.

## Scope
- Attempt host buffered-reader discard before clearing wrapper pushback state.
- Propagate discard errors and unexpected partial discard.
- Preserve the pending byte when the host discard fails.
- Keep regression coverage in object/object_test.go.

## Acceptance
- [x] Input flush performs host discard before committing pushback reset.
- [x] A discard error is propagated.
- [x] A short discard without an error is reported as io.ErrUnexpectedEOF.
- [x] The previously unread byte remains readable after failed Flush.
- [x] No new test file is introduced.
- [ ] Hosted CI: gofmt, full tests, race, fuzz targets, vet, and Lexer/Parser 100% statement coverage.

## Commits
- `e97ac41`: preserve pushback when input flush fails.
- `39ebf90`: add failed-discard regression.
- `41e1d8d`: cover short-discard failure.
- `d83de87`: simplify and harden flush failure assertions.
