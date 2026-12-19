# Increment 1104 — Shared nested BOS branch: repeated index miss then hit

## Goal
Cover a repeated encoded system-name index reached through two shared sibling branches, where the first depth-first Resolver occurrence misses with a non-empty candidate and the second occurrence hits.

## Findings
- Existing `TestBOSSharedBranchesPreserveResolverDepthFirstOrder` exercises shared sibling branches and depth-first order, but uses distinct indices and successful outcomes.
- Existing `TestBOSSharedBranchResolverMissesRetainEncodedNames` exercises misses in both branches, not a miss followed by a hit for the same index.
- Existing nested shared-cycle tests cover traversal and cycle closure, but do not assert this exact same-index outcome transition.

## Incremental checklist
- [x] Inspect shared-branch depth-first and all-miss Resolver tests.
- [x] Confirm same-index miss-then-hit is not directly covered across shared sibling expansions.
- [x] Archive this plan before implementation.
- [x] Add one focused test to existing `parser/parser_test.go`, reusing a shared nested branch referenced by two siblings.
- [x] Assert Resolver call order for the repeated index, preservation of the first unresolved encoded name, successful resolution of the second occurrence, branch AST independence, and final Parser state/cache behavior.
- [x] Keep tests grouped in the existing Parser test file; no production change or new test file unless a defect is found.
- [ ] Recheck CI and inspect real logs if runners start; do not claim unexecuted tests passed.

## Implementation state
- Test commit: `0e1faa3f208e61886a21e3e73f612f63000f9c39`.
- Added `TestBOSSharedBranchesRepeatedIndexMissThenHit` to existing `parser/parser_test.go`; no production changes or new test file.

## Validation state
- Branch: `main`.
- Starting HEAD: `8a320d858c3e3ccf9ba31581782fa95f641855e1`.
- Go CI #3210 remains pending without jobs; Runner Diagnostic #2824 remains queued without steps/logs.
- Test execution is unverified.


## Post-commit CI observation
- Go CI #3211: run `50530498540`, pending with an empty Jobs list.
- Runner Diagnostic #2825: run `50530498530`, validation job `155915687911` queued without steps/logs.
- Go CI #3210 was cancelled after this newer test commit superseded it.
- No test/race/fuzz/coverage/vet pass is claimed; execution remains unverified.
