# Increment 2370 — Repeated Partial Flush with Pushback

## Scope
Cover a shared ReadWrite File retaining wrapper pushback across multiple consecutive output Flush attempts that each publish only a prefix and return an error.

## Test
Added `TestReadWriteFileSharedRepeatedPartialFlushPreservesPushbackOrder` beside the existing `sharedFlushAppendStream` tests in `object/object_test.go`.

## Expected sequence
1. Read `a` with data-bearing EOF and push `a` back.
2. Stage `bc` on the shared writer.
3. First Flush publishes `b` and fails; second publishes `c` and fails.
4. After each failure, verify the staged suffix shrinks correctly while pushback `a` and coalescing remain intact.
5. Read returns `abc` in order, with underlying bytes `bc` consumed exactly once.
6. The data-bearing EOF remains deferred until the next Read; the File stays open.

## Acceptance
- [x] Assert each partial publication and remaining staged suffix.
- [x] Assert pushback/coalescing survive both failures.
- [x] Assert ordered combined delivery and exactly-once endpoint consumption.
- [x] Assert deferred EOF and open-file state.
- [x] No production changes and no new test file.
- [ ] Focused/full local Go tests pending; GitHub file interface has no local Go shell. CI results ignored.

Test commit: `f357e6ce13d3a70fe384956b94c5e7fe4f722d97`.

Estimated completion: 80% (test and static review complete; runtime validation pending).
