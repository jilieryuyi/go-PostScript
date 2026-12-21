# Increment 1820 — flushfile recovery after data-plus-error reads

## Goal
Verify that `File.Flush` correctly handles an underlying `Read` that returns both discarded bytes and a non-EOF error. The current Flush attempt must report the error without clearing wrapper pushback; a later retry must continue draining from the advanced host stream and complete normally.

## Scope
- Add a focused subtest to the existing `object/object_test.go` Flush suite.
- Use `sequenceFileReader` to return data plus a transient error, then more data, then EOF.
- Verify the first Flush surfaces the original error, leaves the file open, and preserves wrapper pushback.
- Verify retry drains remaining input, clears pushback, records EOF, and does not close the file.
- Run gofmt, focused/full tests, race, configured fuzz, vet, coverage, and hosted CI; fix evidenced failures.

## Progress
- [x] Add `TestFileFlushRecoversAfterDataAndErrorFromSameRead` in `object/object_test.go`; verify a direct Flush drain receives `n>0` plus a transient error, preserves pushed-back input, and retry drains to EOF.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: regression coverage committed in `7d311ba` and corrected in `d098f82`; validation pending.
