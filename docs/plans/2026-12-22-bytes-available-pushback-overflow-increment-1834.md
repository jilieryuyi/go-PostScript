# Increment 1834 — BytesAvailable pushback count overflow

## Goal
Prevent the unread-byte adjustment from overflowing when a reader reports the largest representable int count, and pin down unknown-count behavior with pushback.

## Findings and implementation
- The count was incremented as an int before conversion to int64. A reader reporting MaxInt and an outstanding pushback byte could wrap to a negative value.
- Convert the known count first, then increment only below MaxInt64 (saturating at MaxInt64).
- Add tests for MaxInt saturation and unknown Len/Buffered counts with one pushback byte.
- Keep tests in object/object_test.go.

## Progress
- [x] Fix pushback count overflow.
- [x] Add max-count and unknown-count regression tests.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: implementation committed; validation pending.
