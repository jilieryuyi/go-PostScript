# Increment 740 — reverse-order overlapping BOS token-view coverage

**Date:** 2026-12-19  
**Branch:** main  
**Status:** Regression test and plan/status archives committed; runtime validation pending.

## Audit findings
- Cross-token reverse-order overlapping view tests already exist for []any and []byte.
- BinaryObjectSequence.Objects uses its own sorted region table and predecessor lookup.
- Existing BOS tests cover overlapping views, adjacent views, capacity tails, cycles, and shared graph identity, but the reverse-order cross-token overlap case was not explicit.

## Scope
Add TestNewPreservesReverseOrderOverlappingBOSObjectSlicesAcrossTokens to parser/parser_test.go. The first token references an interior Objects view and the second token references a wider view beginning earlier in the same backing array.

The test asserts:
- Both sequence views retain their original lengths and capacities.
- Their cloned object tables share the expected element addresses at the overlapping offsets.
- A nested []byte payload is detached from caller storage while remaining shared through the overlapping cloned views.
- Mutating a shared cloned object record is visible through the other view and does not mutate the source table.

No production change and no new test file.

## Completion checklist
- [x] Audit existing reverse-order cross-token tests.
- [x] Add missing BinaryObjectSequence.Objects reverse-order overlap test.
- [x] Verify object-record aliasing, nested payload sharing, and source isolation.
- [x] Keep tests consolidated in parser/parser_test.go.
- [x] Update DEVELOPMENT_PLAN.md and DEVELOPMENT_STATUS.md.
- [ ] Run gofmt, focused regression test, go test ./parser, go test ./..., race, vet, and coverage.
- [ ] Review CI independently; CI failure does not block the next increment.

## Validation
The available GitHub operations commit and inspect files but do not execute Go commands. Formatting, compilation, and test execution have not been performed in this session. No test pass is claimed.

## CI follow-up
- Go CI #2562 and Runner Diagnostic #2176 failed on test commit 7a02ab2.
- Both jobs exposed null step lists and log URLs; downloading either job log returned BlobNotFound (404).
- The failure cause is unknown. No local formatting, compilation, or test pass is claimed.
