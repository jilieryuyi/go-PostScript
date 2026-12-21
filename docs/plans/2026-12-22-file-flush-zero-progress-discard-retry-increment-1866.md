# Increment 1866 — zero-progress buffered Discard remains retryable

## Goal
Harden the File Flush contract when a buffered reader's optional Discard operation reports no progress without an error.

## Scope
- Reuse `transientDiscardReader` and the existing File Flush test group in `object/object_test.go`.
- Assert zero progress maps to `io.ErrUnexpectedEOF`.
- Preserve wrapper pushback across the failed Flush, replay it exactly once, and verify a later Flush drains the still-buffered input to stable EOF.
- Keep production behavior unchanged unless the regression exposes a defect; do not add a test file.

## Validation
- [ ] gofmt
- [ ] focused File Flush tests
- [ ] full `go test ./...`
- [ ] Race
- [ ] configured Fuzz and Vet
- [ ] hosted Go CI
- [ ] coverage gates

## Progress
- [x] Regression test added to `object/object_test.go`.
- [ ] Validation and CI acceptance pending.
