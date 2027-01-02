# Increment 1766 — Close cleanup without an underlying Closer

## Goal
Verify terminal Close behavior for a write-only File whose Writer supports Flush but no underlying io.Closer was supplied.

## Scope
- Flush failure is returned to the caller.
- Close still marks the File terminally closed and releases the Writer reference.
- Repeated Close is a no-op and does not retry Flush.
- Reuse the existing Close lifecycle tests in object/object_test.go.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI
