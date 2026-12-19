# Increment 1106 — Shared BOS target: shallow resolution succeeds, deeper occurrence panics

## Goal
Cover a Resolver panic on the second occurrence of one shared encoded-name target when the first occurrence is reached by a shallow path and the second by a deeper path. Verify no partial Program escapes and the failed Parse result is stable.

## Findings
- Existing tests cover mid-BOS Resolver panic, later-token panic, and shared target same-index miss-then-hit at different depths.
- No direct test combines a successful shallow resolution of a shared target with a panic on its deeper repeated occurrence.
- This case verifies traversal order and transaction boundary together, while ensuring callback side effects are not incorrectly retried after cached failure.

## Incremental checklist
- [x] Refresh main HEAD and recent Actions runs.
- [x] Inspect existing BOS panic, shared-target, and parser failure-cache tests.
- [x] Confirm shallow-success/deep-panic on the same shared target is not directly covered.
- [x] Archive this plan before implementation.
- [x] Add regression to existing `parser/parser_test.go` only.
- [x] Assert same-index Resolver order, original panic payload, nil Program, cursor/depth failure boundary, cached error identity, and no repeated callbacks.
- [ ] Recheck CI and inspect runner logs if available; do not claim test success without execution evidence.

## Implementation
- Added `TestParseSharedBOSTargetDifferentDepthResolverPanicRollsBackProgram` to existing `parser/parser_test.go`.
- The first shallow occurrence resolves successfully; the deeper occurrence of the same index panics. Assertions cover the original panic payload, nil Program, token-boundary cursor/depth, cached error identity, and no repeated callbacks.
- Test commit: `d34b8175da81fabd89e40c5efb8aa80339f9b25a`.
- No production code change and no new test file.

## Validation baseline
- Branch: `main`.
- Starting HEAD: `a7eca960c7c398a2b361cee96351ccd476bd0524`.
- Go CI #3212 pending with no jobs; Runner Diagnostic #2826 queued without steps/logs.
- Previous Go CI runs were cancelled after newer commits superseded them; no actual test pass is established.


## Post-commit CI observation
- Go CI: run `50530923755`, pending with an empty Jobs list.
- Runner Diagnostic: run `50530923787`, validation job `155917025064` queued without steps/logs.
- The prior Go CI run for Increment 1105 was cancelled after this newer commit superseded it; cancellation is not a test failure.
- No test/race/fuzz/coverage/vet pass is claimed; execution remains unverified.
