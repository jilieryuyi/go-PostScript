# Increment 1709 — bytesavailable after consuming pushback

## Goal
Verify bytesavailable remains observational after the pushed-back byte has been consumed while EOF is still deferred.

## Scope
- Extend TestReadOperatorConsumesPushbackBeforeDeferredEOF in vm/vm_test.go.
- Query bytesavailable after VM read consumes the pushed-back byte but before the next read observes EOF.
- Expect -1 because EOF is known and no pushed-back byte remains.
- Assert the query leaves the file open and does not invoke Close; the following read still observes EOF and performs the existing single close.
- Keep all related assertions in the existing test.

## Acceptance
- [x] Add post-pushback-consumption bytesavailable query.
- [x] Assert -1 and no premature close.
- [x] Preserve subsequent EOF handling assertions.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression extended and committed; validation pending.
