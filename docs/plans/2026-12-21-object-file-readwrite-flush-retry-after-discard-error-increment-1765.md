# Increment 1765 — ReadWrite Flush retry after transient input-discard failure

## Goal
Verify that a ReadWrite file remains recoverable when output Flush succeeds but buffered input discard fails transiently.

## Scope
- First Flush must propagate the input discard error and leave the file open.
- Wrapper state and buffered input remain available for a retry.
- Second Flush retries output and input phases and completes the drain.
- A subsequent Read observes EOF, not stale buffered bytes.
- Reuse object/object_test.go and its existing Flush test section.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI
