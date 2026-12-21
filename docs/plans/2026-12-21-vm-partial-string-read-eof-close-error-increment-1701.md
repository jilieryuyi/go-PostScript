# Increment 1701 — Partial string reads with EOF close failures

## Goal
Cover the resource-lifecycle boundary where a string-oriented file reader consumes some input, then observes EOF, but the underlying file closer itself returns an error.

## Scope
- Table-drive readstring, readhexstring, and readline using short input that forces each operator to encounter EOF before filling its destination.
- Use a closer that returns a sentinel error.
- Assert the close error is propagated, operands and destination remain unchanged, and the file is marked closed with exactly one close attempt.
- Keep the regression in vm/vm_test.go with related file-reader lifecycle tests.

## Acceptance
- [x] Add partial-input EOF close-error regression for the three string readers.
- [x] Assert error identity, stack atomicity, destination atomicity, and close-once lifecycle.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.