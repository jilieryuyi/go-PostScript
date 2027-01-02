# Increment 1720 — stable EOF after exhaustion

## Finding
File.Read records EOF from a zero-byte host read, but after returning the deferred EOF it could call the underlying Reader again. A one-shot or non-conforming reader could then return new data or a zero-byte nil result after EOF, violating the wrapper's exhausted-stream state.

## Changes
- After delivering any deferred error, return io.EOF directly whenever the file's EOF state is already set.
- Preserve pending wrapper pushback precedence by checking hasPending before the stable EOF guard.
- Add a regression using sequenceFileReader: first host read returns EOF, a subsequent scripted host read would return unexpected data; assert it is never consumed.
- Keep the test alongside existing EOF tests in object/object_test.go.

## Acceptance
- [x] Make observed EOF stable after deferred EOF delivery.
- [x] Preserve pushed-back bytes before stable EOF.
- [x] Add regression proving no additional host read occurs after EOF.
- [x] Reuse existing object test file; no new test source file.
- [ ] gofmt and focused/full tests, race, configured fuzz, Vet, and Lexer/Parser acceptance.
- [ ] Hosted CI reconciliation.

## Status
Implementation committed to main; validation and CI pending.
