# Increment 1111 — Reused cyclic BOS payload across different enclosing depths

## Goal
Exercise one shared cyclic BOS payload pointer reused by two BOS tokens under different ASCII composite depths. The first occurrence must succeed at the exact depth boundary and invoke its Resolver; the later, more deeply nested occurrence must fail during preflight before invoking Resolver again. Verify top-level Parse rollback and callback isolation.

## Findings
- Existing tests cover nested ASCII depth for one BOS token, repeated cyclic siblings within one BOS token, and shared cyclic graph paths with different depths.
- Existing repeated-token miss-hit-panic tests use BOS roots without enclosing ASCII-depth differences.
- No direct test combines the exact same cyclic payload pointer across token occurrences at different enclosing ASCII depths, exact-boundary success followed by preflight depth failure, and Resolver side-effect suppression on the failing occurrence.
- Keep the test in parser/parser_test.go; no new test file.

## Incremental checklist
- [x] Refresh main, development records, parser implementation, and existing depth/cycle tests.
- [x] Identify repeated payload pointer + varying enclosing depth + Resolver preflight suppression as uncovered.
- [x] Archive plan before test changes.
- [x] Add regression in existing parser/parser_test.go.
- [x] Assert first exact-boundary occurrence succeeds internally, second occurrence fails at its BOS source position, Resolver called only once, Program is nil, and Parser cursor/depth roll back.
- [x] Update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md with implementation and CI observations.
- [ ] Inspect CI jobs/logs; do not claim tests passed without execution evidence.

## Validation baseline
- Branch: main.
- Latest Increment 1110 test commit: eacc66f95f44665cabcc333c9436d6493f40e8f1.
- Latest observed Go CI #3217 pending without jobs; Runner Diagnostic #2831 queued without steps/logs, log fetch returned BlobNotFound.
- Focused/full tests, race, fuzz, coverage, and vet remain unverified.

## Implementation
- Added `TestParseReusedCyclicBOSPayloadAcrossEnclosingDepths` to existing `parser/parser_test.go`.
- Both BOS tokens reuse the exact same cyclic `BinaryObjectSequenceData` pointer.
- The first occurrence runs under one ASCII array at `maxDepth=5` and reaches the exact cycle-closure boundary; the later occurrence is nested two ASCII arrays deep and fails preflight at its BOS source position.
- Resolver is called only for the first occurrence; the second preflight failure causes no callback. The test also checks nil Program, top-level cursor/depth rollback, and cached error identity.
- Test commit: `34e25a219c9747291ddd2f069c26c6d237f69786`.
- No production code changes and no new test file.

## Post-commit CI observation
- Go CI run `50532096962` (#3218) is pending; Jobs list is currently empty.
- No executable test output is available. Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
