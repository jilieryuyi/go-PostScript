# Increment 1837 — zero-length Read preserves UnreadByte eligibility

## Goal
Verify that an empty Read between a successful byte read and UnreadByte does not invalidate the last-byte replay capability.

## Changes
- Reuse bytes.Reader and the existing object/object_test.go file.
- Read one byte, call Read(nil), then UnreadByte and verify the byte can still be replayed.
- Assert the internal last-byte eligibility remains unchanged after the empty read.
- No production change and no additional test file.

## Progress
- [x] Add the regression to object/object_test.go.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: regression committed; validation pending.
