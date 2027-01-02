# Increment 1823 — Shared EOF recovery after partial write error

## Goal
Exercise a shared ReadWrite endpoint that has observed EOF, then accepts some appended bytes while its Write returns a non-EOF error.

## Scope
- Add a dedicated shared Reader/Writer fixture and regression test in the existing `object/object_test.go`.
- Verify the partial byte count and original write error are preserved, while newly appended data becomes readable despite the previously observed EOF.
- Verify availability and EOF transitions after consuming the appended byte.
- No production change unless the regression test exposes a defect.

## Progress
- [x] Add `TestReadWriteFileRecoversSharedEOFAfterPartialWriteError`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: test implementation committed in `b797a9b`; validation pending.
