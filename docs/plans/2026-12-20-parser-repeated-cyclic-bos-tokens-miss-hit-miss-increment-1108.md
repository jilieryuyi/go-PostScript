# Increment 1108 — Repeated BOS token roots over one cyclic payload: miss-hit-miss

## Goal
Exercise three separate BOS token roots that reuse one shared cyclic sequence and the same encoded-name index. Resolver outcomes are miss, hit, then miss. This checks that cycle expansion state and per-occurrence resolution state are reset across token roots without caching a prior hit or miss.

## Findings
- Existing tests cover two top-level roots inside one BOS sequence with same-index miss then hit.
- Existing tests cover repeated BOS tokens resetting cycle expansion state and shared cyclic sequences across token roots, but not a three-token miss-hit-miss outcome sequence on the same encoded-name occurrence.
- Existing same-index per-occurrence tests use two occurrences, not a three-step transition proving a successful middle resolution does not leak to the later token root.

## Incremental checklist
- [x] Refresh main HEAD and Actions state.
- [x] Inspect repeated-token cycle-reset and shared cyclic root Resolver tests.
- [x] Confirm no direct three-token miss-hit-miss test over one reused cyclic sequence.
- [x] Archive plan before implementation.
- [x] Add regression to existing `parser/parser_test.go`.
- [x] Assert callback order, per-token finite cycle closure, miss/hit/miss AST semantics, token spans, Parser state, and cached Parse behavior.
- [ ] Recheck CI and inspect runner logs; do not claim tests passed without execution evidence.

## Implementation
- Added `TestParseRepeatedCyclicBOSTokensResolverMissHitMiss` to existing `parser/parser_test.go`.
- Three token roots reuse the same cyclic BOS sequence and encoded-name index. Resolver outcomes are miss, hit, miss. Assertions cover independent cycle closure/materialization, per-token spans, preserved unresolved names before and after the hit, middle resolved LiteralName, callback order, Parser state, and cached Parse identity.
- Test commit: `68451fc7a83a56b95b470c028ea63250906e4a7d`.
- No production code change and no new test file.

## Validation baseline
- Branch: `main`.
- Starting HEAD: `a75f21dc57b42341bc5a0d2dbcd8e551af258e38`.
- Latest observed Go CI run `50531179144` pending with no jobs; Runner Diagnostic `50531179108` queued without steps/logs.
- Test execution remains unverified.


## Post-commit CI observation
- Go CI run `50531434266`: pending with an empty Jobs list.
- Runner Diagnostic run `50531434252`: validation job `155918612882` queued, no steps/logs yet.
- The previous Go CI run for Increment 1107 was cancelled after this newer test commit superseded it; cancellation is not a test failure.
- No focused/full test, race, fuzz, coverage, or vet execution result is available; do not mark validation passed.
