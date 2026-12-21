# Increment 1695 — Readhexstring to token stream continuity

## Goal
Verify that a file-backed readhexstring operation leaves the stream positioned correctly for a subsequent token operation.

## Scope
- Input stream: `4142 7`; readhexstring destination length: 2.
- Assert readhexstring produces bytes `AB` and a true completion flag.
- Run token on the same file and assert it returns integer 7 and true.
- Assert the file remains open and the closer is not called between operations.
- Keep the test alongside existing VM file-read tests in vm/vm_test.go.

## Acceptance
- [x] Regression test added.
- [ ] gofmt and focused test pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression test committed; validation pending.