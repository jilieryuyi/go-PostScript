# Increment 1115 — Multiple BOS occurrences within one dictionary

## Goal
Cover sequential BOS tokens in a single dictionary where the first occurrence is at the dictionary's direct content depth and the second is nested inside a procedure. Both tokens reuse the exact same cyclic BOS payload. The first reaches the valid depth boundary; the second must fail preflight before another Resolver call.

## Scope
- Add one focused regression to `parser/parser_test.go`; keep parser tests grouped.
- No production changes unless a defect is exposed.
- Assert both BOS tokens are dictionary descendants, shared payload identity, Resolver call count, second-token error position, nil Program, rollback, and cached error identity.

## Checklist
- [x] Refresh main development records, parser code, and adjacent depth/preflight tests.
- [x] Identify missing case: two BOS occurrences in the same dictionary at different enclosing depths; prior increment placed first and second occurrences in different top-level contexts.
- [x] Archive plan before implementation.
- [x] Add focused test in `parser/parser_test.go`.
- [x] Verify the shallow direct dictionary occurrence resolves once and nested occurrence fails before a second callback.
- [x] Update plan index, status, and log with commit and CI observations.
- [x] Inspect CI jobs/logs; do not claim tests passed without execution evidence.

## Validation baseline
- Branch: `main`.
- Prior test commit: `36e9d43189cd06551e29f56e0bde32838a8cf0e7`.
- Go CI run `50532748466` (#3221) pending with no jobs; Runner Diagnostic `50532748463` (#2835) queued with no steps/log URL.
- No actual test execution evidence is available from the previous increment.

## Implementation
- Added `TestParseMultipleSharedCyclicBOSPayloadsWithinDictionaryDepths` to existing `parser/parser_test.go`.
- Both BOS tokens are descendants of the same dictionary and share the exact same cyclic `BinaryObjectSequenceData` pointer; the first is directly inside the dictionary and the second is inside a nested procedure.
- With maxDepth=5, the direct occurrence resolves once at the valid boundary; the nested occurrence fails preflight at its BOS token without a second Resolver callback.
- Asserts nil Program, error position/message, parser cursor/depth rollback, and cached error identity.
- Test commit: `48c34fc39c2b18e9437244595037a29557b29392`.
- No production changes and no new test file.
## CI observation
- Go CI run `50532914207` (#3222): pending with an empty Jobs list.
- Runner Diagnostic run `50532914219` (#2836): queued; validation job `155923279633` has no steps/log URL.
- No executable test output is available. Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
