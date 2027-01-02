# Increment 2369 — Partial Write, Pushback, and Flush Retry

## Scope
Cover the interaction between a data-bearing EOF, queued pushback, a partial shared write, an output Flush that publishes bytes before failing, a combined read, a later suffix write, and a successful Flush retry.

## Test
Added `TestReadWriteFilePartialWriteFlushFailurePreservesPushbackOrder` beside the existing shared Flush tests in `object/object_test.go`, reusing `sharedFlushAppendStream`.

## Expected sequence
1. Read `a` with data-bearing EOF and push it back.
2. Write `bc`; the writer accepts `b` and returns the configured error.
3. Flush publishes `b` and returns a publication error, while preserving pushback/coalescing state.
4. Read returns `ab` in logical order.
5. Write the remaining `c`, then retry Flush successfully.
6. The endpoint consumes `bc` exactly once; buffers are empty; Flush EOF is stable and the File remains open.

## Acceptance
- [x] Assert partial write count/error and retained pushback.
- [x] Assert failed Flush publishes only accepted prefix and preserves pushback.
- [x] Assert ordered combined read and suffix write/retry behavior.
- [x] Assert final endpoint consumption, EOF state, and open-file state.
- [x] No production changes and no new test file.
- [ ] Focused/full local Go tests pending; GitHub file interface has no local Go shell. CI results ignored.

Test commit: `7c16ae878bb44bdd14a6fc7817130eb863ba4e14`.

Estimated completion: 80% (test and static review complete; runtime validation pending).
