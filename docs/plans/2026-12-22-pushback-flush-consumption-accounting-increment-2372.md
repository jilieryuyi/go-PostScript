# Increment 2372 — Pushback Flush Consumption Accounting

## Report
Both `TestReadWriteFileSharedRepeatedPartialFlushPreservesPushbackOrder` and `TestReadWriteFilePartialWriteFlushFailurePreservesPushbackOrder` observed `readBytes="abc"` while expecting appended output `bc` exactly once.

## Root cause
The fixture counts the initial input read of `a` in `readBytes`. These tests use that field to assert that bytes published by subsequent Flush operations are consumed exactly once; wrapper pushback is separate from underlying reads.

## Fix
After validating the initial data-bearing EOF read, reset `stream.readBytes` in both tests. Subsequent assertions continue to require `bc` exactly once. All pushback ordering, partial publication/retry, buffer, Flush-count, and EOF assertions remain intact.

## Scope and validation
- [x] Test-only change in `object/object_test.go`.
- [x] No production changes and no new test file.
- [ ] Focused/full local Go tests pending; CI results ignored.

Fix commit: `f20d55738de923b9492049a0d37304f428035ac8`.
Estimated completion: 80% (static review complete; runtime validation pending).
