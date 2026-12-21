# Increment 1604 — validate host I/O contracts

## Goal
Harden object.File against malformed host-provided io.Reader and io.Writer implementations so invalid byte counts cannot trigger out-of-range access or silently violate Go I/O contracts.

## Scope
- Validate read counts against the exact destination slice length on normal and pending-pushback paths.
- Restore a pending byte if the reader violates its count contract while the byte is being delivered.
- Validate write counts and convert a short write with nil error to io.ErrShortWrite.
- Group all regressions in object/object_test.go.

## Acceptance
- [x] Reject negative and oversized reader counts without panic.
- [x] Preserve pending pushback after an invalid reader count.
- [x] Reject negative and oversized writer counts.
- [x] Normalize short writes to io.ErrShortWrite.
- [x] Keep tests in the existing object/object_test.go.
- [ ] Hosted CI: gofmt, full tests, race, fuzz targets, vet, and Lexer/Parser 100% statement coverage.

## Commits
- `5111ae0`: validate host reader and writer counts.
- `fbe5481`: add malformed I/O contract regressions.
