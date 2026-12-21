# Increment 1698 — Consecutive string-reader stream continuity

## Goal
Verify two different string-oriented file operators can consume adjacent portions of one file stream without losing or duplicating bytes.

## Scope
- Read the first two bytes with readstring.
- Read the following four hexadecimal digits with readhexstring into a two-byte destination.
- Verify decoded payloads are AB and CD, both completion flags are true, and the same file remains open.
- Verify the underlying closer is not called between or after the two reads.
- Keep the regression in vm/vm_test.go with existing file-read operator tests.

## Acceptance
- [x] Add a consecutive readstring → readhexstring stream-continuity regression.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.