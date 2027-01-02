# Increment 2072 — Concurrent Close and terminal operation state

## Scope
Verify simultaneous Close calls serialize to one host close and that all stateful I/O operations reject a terminally closed File.

## Work
- [x] Hold the first underlying Close with channels while a second Close is started.
- [x] Verify both callers complete successfully and the underlying closer is invoked once.
- [x] Verify Read, Write, Flush, BytesAvailable, and UnreadByte reject operations after Close.
- [x] Verify repeated Close remains idempotent.
- [x] Reuse vm/vm_test.go; no production code or additional test file.
- [ ] Run focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
- Test commit: 835525b1a509ecf7f87fc545c9c7a0403f4103f7.
- Audited File.Close: the shared mutex serializes concurrent callers; the first caller finalizes and clears endpoints, while subsequent callers observe closed and return nil. Existing implementation matches the covered contract; no production change justified.

## Status
Regression authoring complete. Runtime validation and hosted CI pending; no test pass is claimed.
