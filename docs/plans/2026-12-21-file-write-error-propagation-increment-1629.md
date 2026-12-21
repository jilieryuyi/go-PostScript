# Increment 1629 — Write errors and short-write propagation

## Goal
Protect File.Write's host-writer contract and ensure error propagation remains stable for partial and full writes.

## Tests
- Partial write with a non-nil writer error preserves the returned byte count and original error.
- Full write with a non-nil writer error still returns the original error.
- Zero-byte write with nil error is normalized to io.ErrShortWrite.
- Tests are grouped in object/object_test.go with the existing host I/O contract tests.

## Checklist
- [x] Regression coverage added.
- [x] Development plan, status, and log updated.
- [ ] Formatting, focused/full tests, race, and hosted CI acceptance.
