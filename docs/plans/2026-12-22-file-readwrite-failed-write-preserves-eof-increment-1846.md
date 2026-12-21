# Increment 1846 — failed shared-endpoint writes preserve EOF

## Goal
Ensure an unsuccessful write that makes no progress cannot clear EOF on a shared ReadWrite endpoint.

## Changes
- Add a minimal comparable reader/writer test double embedding bytes.Buffer and returning zero bytes from Write.
- Reuse object/object_test.go for the regression.
- Verify File.Write translates zero progress with nil error to io.ErrShortWrite and leaves EOF/pending state unchanged.
- No production change and no additional test file.

## Progress
- [x] Add the zero-progress shared-endpoint test double.
- [x] Verify failed Write preserves latched EOF and subsequent Read remains EOF.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI.

Status: implementation committed; validation pending.
