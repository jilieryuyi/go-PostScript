# Increment 1780 — Joined lifecycle errors on one shared endpoint

## Goal
Verify error aggregation and terminal resource release when the same object implements the reader, writer, Flush, and closer interfaces and both lifecycle operations fail.

## Coverage
- Use sharedFlushAppendStream as reader, writer, and closer on a ReadWrite File.
- Configure both Flush and Close to return distinct sentinel errors.
- Verify Close attempts both operations once and errors.Is matches both causes.
- Verify the File remains closed, all endpoint references and sharedIO state are cleared, and repeated Close does not retry operations.
- Reuse object/object_test.go and sharedFlushAppendStream.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## Source commit
- 0b2f9e3a70465ea9d0b20ff646d1c43d4ee848cb

## CI
- Lookup and monitor the run corresponding to the source commit. No test success is claimed before execution.

## File organization
- No new test helper or test file.
