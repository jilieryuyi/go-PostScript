# Increment 1706 — token to read deferred-EOF close failure

## Goal
Complete the token-to-file-reader EOF lifecycle matrix by covering the single-byte read operator after token leaves EOF deferred.

## Scope
- Use a reader that returns a complete token and delimiter with deferred EOF.
- Verify token succeeds while the file remains open.
- Verify the subsequent read observes EOF and propagates the failing Close.
- Assert operand-stack atomicity, terminal file closure, and closed-file retry without a second close attempt.
- Keep the regression in vm/vm_test.go alongside existing token/read lifecycle cases.

## Acceptance
- [x] Add token → read deferred-EOF close-error regression.
- [x] Assert token success, delayed EOF close, read error propagation, operand atomicity, and close-once retry behavior.
- [x] Reuse vm/vm_test.go; no new test source file.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.
