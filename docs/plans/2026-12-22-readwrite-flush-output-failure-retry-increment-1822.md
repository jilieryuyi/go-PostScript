# Increment 1822 — ReadWrite Flush output failure retry

## Goal
Verify that a `FileReadWrite` Flush commits output before draining input, and that an output Flush failure leaves input state untouched so the caller can retry safely.

## Scope
- Add a retryable writer and regression test in the existing `object/object_test.go` file.
- First output Flush fails transiently; assert no input Reader calls, no EOF transition, and no file close.
- Retry output Flush successfully; assert input is drained through EOF and the file remains open.
- Keep related tests grouped; no production change unless behavior contradicts the intended ordering.
- Validate with gofmt, focused/full tests, race, configured fuzz, vet, coverage, and hosted CI.

## Progress
- [x] Add `TestReadWriteFileFlushOutputFailurePreservesInputForRetry` in `object/object_test.go`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: regression coverage committed in `6758f1d`; validation pending.
