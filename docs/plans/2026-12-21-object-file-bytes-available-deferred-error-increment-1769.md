# Increment 1769 — BytesAvailable around deferred reader errors

## Goal
Pin the availability contract while a non-EOF reader error is deferred behind returned data and wrapper-level pushback.

## Coverage
- Assert 0 available bytes while a deferred error is pending and no pushback byte exists.
- Assert 1 available byte while wrapper pushback is pending.
- Assert availability returns to 0 after pushback is consumed.
- Assert the original deferred error is delivered by the next Read.
- Extend the existing object/object_test.go test; no new test file.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI
