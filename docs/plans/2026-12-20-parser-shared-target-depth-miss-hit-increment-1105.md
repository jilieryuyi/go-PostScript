# Increment 1105 — Shared BOS target reached at different depths: miss then hit

## Goal
Exercise one shared encoded-name target reached first through a shallow top-level root and then through a deeper wrapper root. The same Resolver index must be called independently: first miss (with a non-empty candidate), then hit.

## Findings
- Existing shared mixed-outcome coverage tests repeated indices and shared targets, but its outcomes are a successful empty Type 3 hit, a Type 6 miss, then two hits.
- Existing nested shared-cycle mixed-path coverage checks hit/miss outcomes across roots at different path depths, but it uses different encoded indices for the hit and miss.
- Existing Increment 1103/1104 tests cover same-index miss-then-hit across roots/branches at matching traversal depth.
- The combined boundary—same index, miss then hit, and shared target reached through different nesting depths—is not directly asserted.

## Incremental checklist
- [x] Inspect shared deep mixed outcomes and shared-cycle mixed-depth tests.
- [x] Confirm the same-index miss-then-hit combination across different path depths is not directly covered.
- [x] Archive this plan before implementation.
- [x] Add focused regression to existing `parser/parser_test.go` with two top-level roots referencing one shared target through different nesting depths.
- [x] Assert Resolver call order, first miss preservation, second hit semantics, per-root AST shape, Parser state and cached Parse behavior.
- [x] Keep tests grouped in the existing Parser test file; avoid production changes and new test files unless a defect is found.
- [ ] Recheck CI; inspect actual runner logs if available. Do not claim tests passed without execution evidence.

## Implementation state
- Test commit: `50a4671413c8b9350583b5c9449e4fb4d838d370`.
- Added `TestParseSharedBOSTargetDifferentDepthMissThenHit` to existing `parser/parser_test.go`; no production change or new test file.

## Validation state
- Branch: `main`.
- Starting HEAD: `69bfcff235c7cc4a352162eb013315b5399fcb10`.
- Go CI #3211 remains pending with no jobs; Runner Diagnostic #2825 remains queued without steps/logs.
- Test execution remains unverified.


## Post-commit CI observation
- Go CI #3212: run `50530711983`, pending with an empty Jobs list.
- Runner Diagnostic #2826: run `50530711960`, validation job `155916348071` queued without steps/logs.
- Go CI #3211 was cancelled after this newer test commit superseded it.
- No test/race/fuzz/coverage/vet pass is claimed; execution remains unverified.
