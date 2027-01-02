# Increment 1767 — concurrent state-query and Close serialization

## Goal
Exercise concurrent public state queries while a File transitions to terminal Close.

## Scope
- Audit state-query methods for consistent File mutex protection.
- Concurrently invoke Access, CanRead, CanWrite, and IsClosed while Close runs.
- Verify terminal capabilities and closed state after all workers complete.
- Reuse object/object_test.go.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI
