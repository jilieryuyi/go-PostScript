# Increment 1712 — zero-length read with pending pushback and deferred error

## Goal
Verify Read(nil) is a strict no-op even when a pushed-back byte and a deferred reader error coexist.

## Scope
- Extend the existing "pushback precedes deferred error" subtest in object/object_test.go.
- After UnreadByte, issue Read(nil).
- Assert it returns (0, nil), BytesAvailable remains 1, and duplicate UnreadByte remains rejected.
- Preserve the established order: pushed-back byte first, deferred reader error next.

## Acceptance
- [x] Cover zero-length read while pushback and deferred non-EOF error are pending.
- [x] Assert pushed-back byte remains available after Read(nil).
- [x] Assert byte/error ordering remains unchanged.
- [x] Reuse existing object/object_test.go test; no new test file.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression extended and committed; validation pending.
