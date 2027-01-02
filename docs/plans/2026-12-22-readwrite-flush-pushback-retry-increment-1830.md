# Increment 1830 — Preserve ReadWrite pushback when Flush input draining fails

## Goal
Exercise the combined ReadWrite path where output Flush succeeds, input draining returns data plus a transient error, and the wrapper has a pushed-back byte.

## Scope
- Add one focused regression to the existing `object/object_test.go`.
- Verify the failed input drain does not discard pushback or close the File.
- Verify retry repeats output Flush, completes input draining, clears wrapper input, and latches stable EOF.
- Reuse existing `sequenceFileReader` and `retryableFlushWriter`; no new helper or test file.
- No production change unless the regression exposes a defect.

## Progress
- [x] Add `TestReadWriteFileFlushRetryPreservesPushbackAfterInputDrainError`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and Lexer/Parser coverage gates.
- [ ] Inspect hosted CI results and repair evidenced failures.

Status: regression implementation committed; execution and CI validation pending.
