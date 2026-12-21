# Increment 1972 — Procedure stack operators and alias concurrency contract

## Scope
Close procedure-backed `aload`/`astore` permission and failure-atomicity gaps, and document the synchronization contract for shared composite access state.

## Progress
- [x] Verify procedure `aload` permits ReadOnly and rejects ExecuteOnly/NoAccess without consuming the operand.
- [x] Verify procedure `astore` updates writable procedures and rejects restricted procedures without changing the stack or procedure contents.
- [x] Document that Array aliases, Identity, and their shared access state require external synchronization for concurrent access.
- [x] Audit procedure consumers and fix `bind` to require write permission for root and nested procedures.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.

## Validation
- Tests were added to the existing `vm/vm_test.go`; no new test file was created.
- Local Go commands have not been executed in this environment. Hosted CI status must be checked before declaring validation complete.
