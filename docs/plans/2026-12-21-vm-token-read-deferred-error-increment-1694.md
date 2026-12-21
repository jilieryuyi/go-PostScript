# Increment 1694 — Token to read deferred-error recovery boundary

## Goal
Verify a complete token can be returned when a reader supplies its delimiter together with a deferred non-EOF error, and that the next file operation surfaces that error atomically.

## Scope
- Use the existing data-plus-error reader with input `123 `.
- Assert token returns integer 123 and true while leaving the file open.
- Execute read next and assert the deferred error is propagated.
- Assert read operands remain unchanged and the file/closer lifecycle remains open / zero closes.
- Keep tests consolidated in vm/vm_test.go.

## Acceptance
- [x] Regression case added beside existing VM file-token tests.
- [ ] gofmt and focused test pass.
- [ ] Full Go test suite, race detector, configured fuzz jobs, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failure.

## Status
Regression test committed; validation pending.