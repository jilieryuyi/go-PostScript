# Increment 1704 — token to readline deferred-EOF close failure

## Goal
Verify that a successful file-form token operation can leave EOF deferred, and that a subsequent readline correctly propagates a failing close without mutating its operands or destination.

## Scope
- Feed a complete token and its delimiter with a deferred EOF from the same reader call.
- Make the underlying closer return a sentinel error when readline observes the deferred EOF.
- Assert token succeeds and leaves the file open until the next operator observes EOF.
- Assert readline propagates the close error atomically, closes once, and rejects retry as a closed-file operation.
- Keep regression coverage in vm/vm_test.go with existing token/readline lifecycle tests.

## Acceptance
- [x] Add token → readline deferred-EOF close-error regression.
- [x] Assert token result, delayed close, readline error propagation, operand/destination atomicity, and close-once retry behavior.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.
