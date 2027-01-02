# Increment 1761 — Recover pushed-back input after invalid Reader count

## Goal
Protect the wrapper-level pushback byte when the underlying Reader violates the io.Reader count contract during a combined read.

## Scope
- Exercise File.Read after UnreadByte when the subsequent underlying Reader returns a count larger than the supplied slice.
- Assert the invalid count is surfaced as an error.
- Assert the wrapper restores the pushed-back byte and permits a later valid read to return it before subsequent stream data.
- Keep the regression in object/object_test.go with the existing File read-contract tests.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI
