# Increment 1831 — BytesAvailable across deferred-error boundary

## Goal
Verify that BytesAvailable does not expose buffered bytes while a deferred non-EOF read error is still pending, and reports those bytes after the caller observes the error.

## Scope
- Add one focused regression in existing `object/object_test.go`.
- Reuse the existing test organization and add one small Len-capable scripted reader fixture adjacent to `dataAndErrorReader`.
- Assert availability before error delivery, after error delivery, and after buffered bytes are consumed.
- No production change unless the regression exposes a defect.

## Progress
- [x] Add `deferredErrorLenReader` fixture and `TestFileBytesAvailableRevealsBufferedDataOnlyAfterDeferredError`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, and coverage gates.
- [ ] Inspect hosted CI and remediate evidenced failures.

Status: regression implementation committed; execution and CI validation pending.
