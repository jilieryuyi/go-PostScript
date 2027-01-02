# Increment 1832 — BytesAvailable with pushback around deferred errors

## Goal
Cover the full ordering boundary between an unread byte, a deferred non-EOF error, and bytes remaining in a Len-capable reader.

## Scope
- Add one focused regression to existing `object/object_test.go`.
- Reuse `deferredErrorLenReader` from Increment 1831.
- Assert pushback is counted first, the deferred error blocks later buffered bytes, and those bytes become visible only after error delivery.
- No production change unless the test exposes a defect.

## Progress
- [x] Add `TestFileBytesAvailablePushbackThenDeferredErrorThenBufferedData`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, and coverage gates.
- [ ] Inspect hosted CI and remediate evidenced failures.

Status: regression implementation committed; execution and CI validation pending.
