# Increment 1778 — Write queued behind failing endpoint Close

## Goal
Verify a concurrent Write cannot reach the writer while Close is blocked in the underlying endpoint closer, including when endpoint Close fails.

## Coverage
- A blocking endpoint closer pauses Close while the File mutex remains held.
- A concurrent Write starts during the blocked Close.
- Endpoint Close is released with a configured error; Close propagates that error.
- The waiting Write receives a closed-file error and does not mutate output.
- Repeated Close is a no-op and endpoint Close is called exactly once.
- Reuse object/object_test.go and blockingFileCloser; no new test file.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## Source commit
- 9ff82fa7b914476c2de3c642c5aec0eaecc43839

## CI
- Lookup and monitor the run corresponding to this source commit. No test success is claimed before execution.

## File organization
- Keep this regression in object/object_test.go.
