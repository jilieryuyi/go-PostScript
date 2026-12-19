# Increment 1107 — Shared cyclic BOS roots: repeated name miss then hit

## Goal
Cover the combination of a shared cyclic BOS subgraph, repeated top-level roots, and a same-index Resolver outcome changing from miss to hit. Verify cycle closure expansion is independent per root and does not suppress Resolver calls for ordinary name occurrences.

## Findings
- Existing tests cover shared multiple cycles with Resolver misses, shared cyclic roots with successful outcomes, and same-index miss-then-hit across shared targets at differing depths.
- No direct regression combines a shared cyclic component reached from multiple top-level roots with the same encoded-name index resolving miss on the first root and hit on the second.
- The test should preserve the existing grouped parser test file and require no production change unless it exposes a defect.

## Incremental checklist
- [x] Refresh main HEAD and recent Actions state.
- [x] Inspect shared-cycle, cycle-closure, and same-index miss/hit tests.
- [x] Confirm this combined cycle + per-root Resolver outcome case is not directly covered.
- [x] Archive plan before implementation.
- [x] Add focused regression to existing `parser/parser_test.go`.
- [x] Assert callback order, finite cycle closure per root, miss preservation, hit conversion, independent AST storage, Parser state and cached Parse behavior.
- [ ] Recheck CI and inspect runner logs if available; do not claim tests passed without execution evidence.

## Implementation
- Added `TestParseSharedCyclicBOSRootsRepeatedIndexMissThenHit` to existing `parser/parser_test.go`.
- Both top-level roots reach one shared cyclic array. The first Resolver occurrence misses with a non-empty candidate; the second same-index occurrence resolves successfully.
- Assertions cover per-root finite cycle closure, original encoded literal preservation, later LiteralName conversion, distinct AST storage, callback order, Parser state and cached Parse identity.
- Test commit: `d2500490196e83f1dca24d7a20fe3a1f286d58d5`.
- No production code change and no new test file.

## Validation baseline
- Branch: `main`.
- Starting HEAD: `59ed78b4dc74306c7999fb7d643aa57ea2d6bc17`.
- Go CI run `50530923755` pending with no jobs; Runner Diagnostic `50530923787` queued without steps/logs.
- Test execution remains unverified.


## Post-commit CI observation
- Go CI run `50531179144`: pending with an empty Jobs list.
- Runner Diagnostic run `50531179108`: validation job `155917812094` queued, no steps/logs yet.
- The previous Go CI run for Increment 1106 was cancelled after the newer test commit superseded it; cancellation is not a test failure.
- No focused/full test, race, fuzz, coverage, or vet execution result is available; do not mark validation passed.
