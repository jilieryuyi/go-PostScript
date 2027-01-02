# Increment 1770 — Flush retry after deferred Read error

## Goal
Verify the input Flush contract when Read has returned data with a deferred non-EOF error and a wrapper-level pushback byte is pending.

## Coverage
- First Read receives data plus a non-EOF error; data is returned and error deferred.
- UnreadByte pushes the byte back.
- Flush returns the deferred error without discarding pushback or consuming the deferred error.
- Caller consumes pushback and observes the original error.
- Retried Flush drains remaining input and establishes EOF.
- Reuse object/object_test.go; no new test file.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI
