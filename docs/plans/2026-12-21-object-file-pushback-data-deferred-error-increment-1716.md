# Increment 1716 — pushback with data and deferred reader errors

## Goal
Verify that a pushed-back byte combines correctly with a subsequent underlying read that returns data and an error together, or returns only an error.

## Scope
- Extend TestFileReadDefersErrorsUntilReturnedBytesAreConsumed in object/object_test.go.
- Cover underlying additional data plus a non-EOF error.
- Cover an underlying error with no additional data.
- Assert returned bytes precede the preserved deferred error.
- Reuse sequenceFileReader and the existing test file.

## Acceptance
- [x] Cover pushback + additional bytes + deferred error.
- [x] Cover pushback + error without additional bytes.
- [x] Assert exact returned byte sequence and deferred error preservation.
- [x] Avoid new helper and test files.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression cases added and committed; validation pending.
