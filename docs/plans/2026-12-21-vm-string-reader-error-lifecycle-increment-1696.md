# Increment 1696 — Non-EOF string-reader error lifecycle

## Goal
Verify failed string-oriented file reads preserve VM operands and target data without prematurely closing the file, and that explicit cleanup closes the underlying resource exactly once.

## Scope
- Extend the existing table-driven deferred-error regression for readstring, readhexstring, and readline.
- Use a counting closer for every operator case.
- Assert original reader error, unchanged operand stack, unchanged destination string, open file, and zero close calls after failure.
- Explicitly close the file and assert closed state with exactly one underlying close.
- Keep the cases together in vm/vm_test.go.

## Acceptance
- [x] Lifecycle assertions added to the shared regression.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression extension committed; validation pending.