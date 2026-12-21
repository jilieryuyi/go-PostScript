# Increment 1862 — zero-length Read never touches the host reader

## Goal
Verify the zero-length Read fast path is a strict no-I/O operation, not merely a return of (0, nil). This protects scripted/one-shot readers and ensures data or errors remain available to the next non-empty read.

## Coverage
- Add a case to the existing zero-length Read tests in object/object_test.go using sequenceFileReader.
- Verify nil and empty slices do not increment readCalls or consume scripted results.
- Then perform a non-empty Read and verify the original data+error result is delivered with the established deferred-error contract.
- Reuse existing fixture and test file; no new fixture or test file.

## Progress
- [x] Add `TestFileReadZeroLengthDoesNotCallHostReader` to `object/object_test.go`, reusing `sequenceFileReader`.
- [x] Verify both nil and empty slices leave host read-call count and scripted results untouched; the subsequent non-empty read receives the original data and deferred error.
- [ ] Run gofmt, focused/full tests, Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures.

## Validation status
- Go CI #5257 (`50862534434`) covers regression commit `0b84b8f2`; its `test` job is queued with no executed steps. Earlier #5256, #5253, #5252, and #5250 are also queued with no steps.
- A fresh local clone/test attempt failed because the environment could not resolve github.com. Consequently gofmt and Go tests were not run; no pass is claimed.

Status: regression test committed; validation pending.
