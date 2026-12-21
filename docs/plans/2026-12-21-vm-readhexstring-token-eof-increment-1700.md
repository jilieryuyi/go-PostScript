# Increment 1700 — Exact-length hex read followed by EOF token

## Goal
Verify EOF ownership and idempotent file closure when readhexstring consumes the final available bytes exactly and token is the first subsequent operator to observe EOF.

## Scope
- Read two decoded bytes from a file containing exactly `4142` using readhexstring.
- Confirm the exact-length read returns `AB`, true, and leaves the file open.
- Execute token on the same file and confirm it returns the EOF false result and closes the file once.
- Execute token again against the already-closed file and confirm false without a second underlying close.
- Keep the regression in vm/vm_test.go alongside related file-reader lifecycle tests.

## Acceptance
- [x] Add exact-length readhexstring → token-at-EOF lifecycle regression.
- [x] Assert decoded bytes, stack shape, EOF result, and close-once behavior.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.