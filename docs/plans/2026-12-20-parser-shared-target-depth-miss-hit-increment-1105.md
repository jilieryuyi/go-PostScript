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
- [ ] Add focused regression to existing `parser/parser_test.go` with two top-level roots referencing one shared target through different nesting depths.
- [ ] Assert Resolver call order, first miss preservation, second hit semantics, per-root AST shape, Parser state and cached Parse behavior.
- [ ] Keep tests grouped in the existing Parser test file; avoid production changes and new test files unless a defect is found.
- [ ] Recheck CI; inspect actual runner logs if available. Do not claim tests passed without execution evidence.

## Validation state
- Branch: `main`.
- Starting HEAD: `69bfcff235c7cc4a352162eb013315b5399fcb10`.
- Go CI #3211 remains pending with no jobs; Runner Diagnostic #2825 remains queued without steps/logs.
- Test execution remains unverified.
