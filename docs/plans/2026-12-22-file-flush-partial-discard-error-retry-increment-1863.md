# Increment 1863 — partial buffered discard with error remains retryable

## Goal
Exercise the case where a buffered reader's Discard consumes a positive prefix and also returns an error. File.Flush must report the error without dropping wrapper pushback or falsely declaring EOF; a later retry must drain the remaining buffered input.

## Coverage
- Extend the existing transientDiscardReader fixture with an opt-in partial-discard count while preserving its current zero-progress first-failure behavior by default.
- Add a subtest to the existing File Flush test group in object/object_test.go.
- Start with buffered input and one pushed-back byte; first Flush discards a prefix and returns a sentinel error.
- Verify the pushed-back byte remains readable exactly once, then retry Flush and verify remaining input is drained and EOF is stable.
- No new test file; reuse existing fixture and test grouping.

## Progress
- [x] Extend the existing `transientDiscardReader` fixture with an opt-in partial-discard count while retaining its default transient-error behavior.
- [x] Add a subtest to the existing File Flush test group: a positive partial `Discard` plus error preserves pushed-back input; after replaying the pushed-back byte, a retry drains the remaining buffered bytes and establishes stable EOF.
- [ ] Run gofmt, focused/full tests, Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures.

Status: planned; implementation pending.
