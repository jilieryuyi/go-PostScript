# Increment 1702 — String-reader retries after EOF close failure

## Goal
Verify that string-oriented file operators remain terminal and atomic after EOF triggers a failing underlying Close.

## Scope
- Extend the existing partial-input EOF close-error table for readstring, readhexstring, and readline.
- Retry each operator after the first call propagates the closer's sentinel error.
- Assert the retry reports the closed-file error, leaves operands and destination bytes unchanged, and does not call the underlying closer again.
- Keep the regression in vm/vm_test.go beside related file-reader lifecycle tests.

## Acceptance
- [x] Add retry-after-close-error coverage for all three string readers.
- [x] Assert closed-file error, operand atomicity, destination atomicity, and close-once lifecycle.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.
