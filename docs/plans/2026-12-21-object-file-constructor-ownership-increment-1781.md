# Increment 1781 — Constructor rejection and endpoint ownership

## Goal
Lock down NewFile's validation boundary: failed construction must not take ownership of or close caller-provided resources, and typed-nil writer handling must match reader handling.

## Coverage
- Missing required reader with a valid writer and closer is rejected without closing the closer.
- Missing required writer with a valid reader and closer is rejected without closing the closer.
- Invalid access with valid endpoints and closer is rejected without closing the closer.
- Typed-nil writer implementations backed by func, map, slice, and channel kinds are rejected.
- Reuse countingFileCloser and existing typed-nil endpoint types.
- Keep all tests in object/object_test.go.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## Source commit
- 29fc5e75088c53d44858ce64162e449921d78fcf

## CI
- Lookup and monitor the run corresponding to the source commit. No test success is claimed before execution.

## File organization
- No new test helper or test file.
