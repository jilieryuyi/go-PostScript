# Increment 1852 — partial shared Flush failure and retry

## Goal
Verify that a shared endpoint can publish only a prefix during a failed Flush, expose that prefix despite an earlier EOF, and safely publish the remaining suffix on retry.

## Coverage
- Extend the existing sharedFlushAppendStream test double with an optional flushLimit; zero retains its previous all-at-once behavior.
- Reuse object/object_test.go; no new test file.
- Observe EOF, then fail Flush after publishing only the first two bytes.
- Verify the published prefix is readable, the suffix remains staged, and EOF is re-established after the prefix is consumed.
- Retry Flush successfully and verify the remaining suffix is published and drained exactly once, with stable EOF afterward.

## Progress
- [x] Add partial-publication behavior to the existing test helper without changing default behavior.
- [x] Add regression for failed partial Flush followed by successful retry.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI.

Status: test coverage committed; validation pending.
