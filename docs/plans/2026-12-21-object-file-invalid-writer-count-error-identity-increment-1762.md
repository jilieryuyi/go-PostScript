# Increment 1762 — Preserve Writer errors accompanying invalid counts

## Goal
Do not lose a host Writer's error when the same call also violates the io.Writer count contract.

## Scope
- Keep returning a clear invalid-count diagnostic for negative and oversized counts.
- Preserve any accompanying Writer error in the returned error chain.
- Verify errors.Is can still identify the original Writer cause.
- Keep tests in object/object_test.go alongside existing host endpoint contract tests.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI
