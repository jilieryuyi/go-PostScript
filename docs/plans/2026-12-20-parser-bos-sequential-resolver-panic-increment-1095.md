# Increment 1095 — Resolver panic across sequential BOS tokens

## Goal
Verify parser-wide preflight and runtime cursor semantics when the first BOS token materializes successfully but the Resolver panics while materializing a later BOS token.

## Findings
- Existing TestParserBOSMidResolutionPanicDoesNotReturnPartialProgram covers two roots inside one BOS token.
- Existing metadata-preflight coverage proves later malformed BOS metadata prevents all earlier Resolver side effects.
- Existing panic-cache coverage proves repeated Parse does not re-run callbacks.
- Missing combination: two sequential, independently valid BOS tokens where token one resolves successfully and token two panics during actual materialization.
- Expected: preflight calls no Resolver; runtime callback order is first-token success then second-token panic; Parse returns nil Program; cursor remains at the second BOS token; depth returns to zero; repeated Parse returns the same cached error and does not repeat either callback. First callback's external side effect cannot be rolled back and should be explicitly documented.

## Incremental checklist
- [x] Inspect Parser preflight/materialization, cached error behavior, and existing BOS Resolver panic tests.
- [x] Identify sequential-token cursor boundary not covered by the one-token/two-roots panic test.
- [x] Archive this plan before test changes.
- [x] Add one grouped regression in parser/parser_test.go with two valid BOS tokens and a Resolver panic on the second.
- [x] Assert nil partial Program, callback order/count, failing-token cursor, depth cleanup, and stable cached error.
- [ ] Keep test colocated; no production change or new test file unless a defect is demonstrated.
- [ ] Inspect Go CI and Runner Diagnostic for this test commit.
- [ ] Run focused and full tests only when runner logs show execution; no unsupported pass claims.

## Validation state
- Previous test commit: 8c83f99d509627245195b86c9d1b3dbd11f00e2a.
- Test commit: `38e0c5bcfa2b7e23e724d0866a2b5b9c6a578c8e`.
- Go CI #3200 (run 50528518237) pending with no jobs at last inspection.
- Runner Diagnostic #2814 (run 50528518270) queued without logs.
- CI discovery immediately after the test push returned no workflow runs; Go CI #3200 remained without jobs and Runner Diagnostic #2814 remained queued without logs.
- No test execution evidence available.