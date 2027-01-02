# Increment 1878 — shared Flush publish-then-error preserves pushback for retry

## Goal
Exercise a shared ReadWrite endpoint whose output Flush publishes staged bytes and then returns an error while wrapper input has a pushed-back byte and deferred EOF.

## Scope
- Reuse `sharedFlushAppendStream` in the existing `object/object_test.go`.
- Assert the failed Flush reports its original error, preserves pushback, invalidates stale EOF, and publishes staged output exactly once.
- Verify reads deliver pushed-back input before newly published output, then EOF.
- Clear the injected error and retry Flush; assert no duplicate publication, successful drain, stable EOF, and open file state.
- No new test file; production changes only if a real defect is demonstrated.

## Validation
- [ ] gofmt
- [ ] Focused test: `go test ./object -run TestReadWriteFileSharedFlushFailureAfterPublishPreservesPushbackForRetry`
- [ ] Full `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [x] Hosted Go CI run `50867445980` created for test commit `82338115`; job is queued with no executed steps. This is pending, not passing.

## Progress
- [x] Regression added to existing object test file.
- [x] Test commit: `823381157314de1bd5740378e0cd9761ba76517a`.
- [ ] Local execution and hosted CI validation pending.
