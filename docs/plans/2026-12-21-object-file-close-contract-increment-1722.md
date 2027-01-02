# Increment 1722 — Close lifecycle contract alignment

## Finding
The File.Close implementation and dedicated close lifecycle tests define repeated Close as an idempotent no-op. The broader TestFileObjectAccessAndLifecycle still expected the second Close to fail, contradicting that contract and risking a false CI failure.

## Changes
- Updated the existing lifecycle test to require a nil result from repeated Close.
- Kept close-flush error handling and terminal closed-state behavior unchanged.
- Existing dedicated cases already cover flush failure, close failure, combined errors, exactly-once underlying close, and repeated close after failure.

## Acceptance
- [x] Align general lifecycle assertion with idempotent Close behavior.
- [x] Reuse object/object_test.go; no new test source file.
- [ ] gofmt and focused/full tests, race, configured fuzz, Vet, and Lexer/Parser acceptance.
- [ ] Hosted CI reconciliation and fixes if needed.

## Status
Test contract correction committed to main; validation and CI pending.
