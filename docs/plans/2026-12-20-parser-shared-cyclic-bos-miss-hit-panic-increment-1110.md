# Increment 1110 — Shared cyclic BOS payload miss-hit-panic rollback

## Goal
Extend Resolver failure-atomicity coverage to three token roots that all reuse the exact same cyclic BinaryObjectSequenceData pointer. Resolver outcomes are miss, hit, then panic. This combines the shared-cycle re-materialization path with late-token panic rollback.

## Findings
- Increment 1108 covers the same shared cyclic payload with miss-hit-miss and successful completion.
- Increment 1109 covers miss-hit-panic rollback, but uses three independently allocated acyclic BOS payloads.
- No direct test combines the shared cyclic payload identity, per-token cycle closure/materialization, and third-token Resolver panic.
- Keep the regression in parser/parser_test.go; no new test file.

## Incremental checklist
- [x] Refresh main files and inspect Increment 1108/1109 tests.
- [x] Identify shared cyclic pointer + miss-hit-panic as an uncovered combination.
- [x] Archive this plan before implementation.
- [x] Add focused regression in parser/parser_test.go.
- [x] Assert three same-index calls, original panic value, nil partial Program, cursor at third token, zero depth, and cached error identity.
- [x] Correct Increment 1109 plan-index checkbox drift discovered during review.
- [x] Update plan/status/log with commit IDs and current CI state.
- [ ] Inspect post-commit CI jobs and logs; do not claim unexecuted tests passed.

## Validation baseline
- Branch: main.
- Increment 1109 source test exists in parser/parser_test.go.
- Most recent observed CI for Increment 1109: Go CI pending with no jobs; Runner Diagnostic queued without steps/logs; job log fetch returned BlobNotFound.
- Focused/full tests, race, fuzz, coverage, and vet remain unverified until execution logs are available.

## Implementation
- Added `TestParserSharedCyclicBOSTokensResolverMissHitPanicRollsBackProgram` to existing `parser/parser_test.go`.
- Three token roots reuse the exact same cyclic `BinaryObjectSequenceData` pointer. Resolver outcomes are miss, hit, then panic for one encoded-name index.
- Assertions cover same-index callback order, original panic payload, nil partial Program, failing-token cursor 2, depth cleanup, cached error identity, and no repeated callbacks.
- Test commit: `eacc66f95f44665cabcc333c9436d6493f40e8f1`.
- No production code changes and no new test file.

## Post-commit CI observation
- Go CI run `50531857206` (#3217) is pending with an empty Jobs list.
- Runner Diagnostic run `50531857185` (#2831) is queued; validation job `155919938979` has no steps or log URL.
- Fetching the queued job log returned `BlobNotFound`; this is unavailable runner output, not evidence of a test/source failure.
- Focused/full tests, race, fuzz, coverage and vet remain unverified; no pass is claimed.