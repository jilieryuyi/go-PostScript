# Increment 1605 — file close lifecycle and concurrency

## Goal
Verify that File serializes Close with in-flight I/O and that an underlying close error does not reopen or cause repeated closing of the resource.

## Scope
- Exercise an underlying closer that returns an error.
- Verify the File remains closed and refuses subsequent reads after the close error.
- Verify repeated Close does not call the underlying closer again.
- Exercise a blocked in-flight Read racing with Close, then verify both complete in a consistent order.
- Keep regression tests in object/object_test.go.

## Acceptance
- [x] Close error is propagated.
- [x] File remains closed after underlying Close returns an error.
- [x] Underlying Close is invoked exactly once.
- [x] Concurrent Close waits for the in-flight Read and then closes the resource.
- [x] No new test file is introduced.
- [ ] Hosted CI: gofmt, full tests, race, fuzz targets, vet, and Lexer/Parser 100% statement coverage.

## Commits
- `4d53353`: add close lifecycle and concurrent read regressions.
