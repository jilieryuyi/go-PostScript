# Increment 1838 — zero-length Read preserves deferred EOF

## Goal
Cover the EOF variant of the zero-length Read state-preservation contract, complementing the existing deferred non-EOF error regression.

## Changes
- Reuse the existing deferredErrorLenReader fixture and object/object_test.go.
- Produce one byte together with io.EOF, confirming the File defers EOF until the next non-empty Read.
- Call Read(nil), assert (0, nil), and verify the deferred EOF remains queued.
- Deliver EOF on the next Read and verify subsequent reads observe stable EOF.
- No production change and no additional test file.

## Progress
- [x] Add the regression to object/object_test.go.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: regression committed; validation pending.
