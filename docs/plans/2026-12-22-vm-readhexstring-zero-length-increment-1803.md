# Increment 1803 — readhexstring zero-length destination boundary

## Goal
Lock down the zero-length destination behavior of the PostScript `readhexstring` operator and ensure the operation does not consume source bytes when the destination is already full.

## Scope
- Extend the existing `TestReadHexStringOperatorBoundaries` in `vm/vm_test.go`.
- Use an empty writable runtime string and a readable file containing valid hexadecimal input.
- Assert an empty substring, completion flag `true`, and preservation of the first unread source byte.
- Keep the regression in the existing VM test file; do not add a new test file.
- No production change unless the regression demonstrates a mismatch with the established operator contract.

## Progress
- [x] Audited the current `operatorReadHexString` loop and confirmed a zero-length target performs no reads and reports the target as filled.
- [x] Added a regression proving the empty target returns an empty substring and `true` without consuming the first source byte.
- [x] Reused `vm/vm_test.go`; no new test file and no production source change.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz targets, Vet, and coverage gates.
- [ ] Monitor hosted CI for the source commit; repair any evidenced failures and continue development.

## Acceptance
- Empty destination returns empty string and true.
- Input stream remains positioned at its first byte.
- Existing readhexstring boundary and lifecycle tests remain in the same module test file.
- CI result is recorded accurately; queued/cancelled is not reported as passed.

Status: test implemented; validation and hosted CI pending.
