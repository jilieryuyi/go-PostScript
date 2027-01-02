# Increment 1705 — token to string-reader deferred-EOF close failure

## Goal
Cover readstring and readhexstring after token has completed an object while EOF remains deferred, including close failure and retry behavior.

## Scope
- Use a reader returning a complete token and delimiter with deferred EOF.
- Verify token succeeds without closing the file.
- Execute readstring and readhexstring against the same file state; EOF observation must propagate the failing Close.
- Assert operand and destination atomicity, terminal file closure, and closed-file retry without a second close attempt.
- Keep table-driven coverage in vm/vm_test.go.

## Acceptance
- [x] Add readstring and readhexstring deferred-EOF close-error cases after token.
- [x] Assert token success, close-error propagation, destination/operand atomicity, and close-once retry lifecycle.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.
