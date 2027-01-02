# Increment 1703 — Token partial-EOF close failures

## Goal
Cover file-form token behavior when EOF is reached after reading an object but the underlying resource fails to close.

## Scope
- Use a reader that returns a complete PostScript object together with EOF.
- Make the underlying closer return a sentinel error.
- Verify token propagates the close error without publishing token operands.
- Verify the file becomes terminally closed and retry returns a closed-file error without calling the closer again.
- Keep the regression in vm/vm_test.go alongside existing token/file lifecycle tests.

## Acceptance
- [x] Add partial-EOF close-error and operand atomicity coverage.
- [x] Add retry and exactly-once close assertions.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.
