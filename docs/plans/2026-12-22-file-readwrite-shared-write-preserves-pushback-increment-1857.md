# Increment 1857 — shared Write preserves pushback after deferred EOF

## Goal
Verify appending to a shared ReadWrite endpoint after a data+EOF read and UnreadByte preserves the wrapper pushback byte ahead of newly appended data.

## Coverage
- Reuse `sharedEOFAppendStream` and `object/object_test.go`.
- Read the original bytes with deferred EOF, then push back the final byte.
- Write additional bytes through the same endpoint.
- Assert the write clears stale EOF but does not discard the pushed-back byte.
- Assert BytesAvailable includes both the wrapper byte and newly appended bytes.
- Read the pushed-back byte followed by appended data exactly once, then verify stable EOF and that the file remains open.
- No new test file or production change unless the regression exposes a defect.

## Progress
- [x] Add shared Write + pushback + deferred EOF regression in `object/object_test.go`.
- [x] Verify `BytesAvailable` includes the pushed-back byte and appended data, and the next read returns `cnew` exactly once before stable EOF.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures without stopping development.

## Validation status
- Source test commit `ad382d39` is covered by Go CI #5249 (`50860997589`); its `test` job is queued with no executed steps yet.
- Local clone/test execution remains blocked by DNS resolution for github.com; gofmt and Go validation gates are pending.

Status: regression implementation committed; validation pending.
