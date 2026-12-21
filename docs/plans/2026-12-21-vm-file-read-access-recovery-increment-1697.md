# Increment 1697 — File read access-error recovery

## Goal
Prove that a string-oriented file read rejected before I/O leaves the shared stream available to a subsequent valid read operation.

## Scope
- Cover readstring, readhexstring, and readline with a read-only destination string.
- Assert invalidaccess, unchanged operands, unchanged destination bytes, and an open file with no close call.
- Retry with the read operator on the same file and verify it receives the first byte.
- Keep all operator cases together in vm/vm_test.go.

## Acceptance
- [x] Add table-driven cross-operator recovery regression.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.