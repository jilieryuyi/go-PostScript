# Increment 1764 — Preserve shared-endpoint EOF after zero-progress writes

## Goal
Lock down the ReadWrite shared-endpoint transition when a Writer fails without accepting any bytes after the reader has observed EOF.

## Scope
- Verify a zero-progress Write error does not falsely reopen input availability.
- Verify BytesAvailable and Read continue to report stable EOF.
- Verify a later successful positive-byte write reopens the shared stream and makes the accepted byte readable.
- Reuse the existing shared-endpoint state-transition test section and fixture in object/object_test.go.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI
