# Increment 1732 — Deferred input error and Flush retry

## Scope
Verify that a deferred reader error blocks input Flush without losing wrapper pushback, and that Flush can be retried after the caller observes the deferred error.

## Changes
- Added a regression to the existing File.Flush test group in object/object_test.go.
- The scripted reader first returns one byte with a transient error, then remaining input, then EOF.
- The test pushes the byte back, verifies the first Flush returns the deferred error, reads the pushed-back byte before observing the error, retries Flush, and verifies stable EOF.
- No production change and no new test file.

## Acceptance
- [x] First Flush returns the deferred non-EOF error.
- [x] Wrapper pushback remains readable after failed Flush.
- [x] Deferred error is delivered after pushback is consumed.
- [x] A subsequent Flush drains remaining input and records EOF.
- [x] Tests remain consolidated in object/object_test.go.
- [ ] gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and remediate failures.

## Status
Regression test committed to main; formatting, execution, and CI validation pending.
