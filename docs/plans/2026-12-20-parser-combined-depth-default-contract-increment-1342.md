# Increment 1342 — Combined depth/Resolver constructor default contract

Date: 2026-12-20
Target branch: `main`
Base: current `main` after Increment 1341

## Rationale

The combined public constructor must retain the established safe fallback for non-positive nesting limits. Test that contract through the combined API itself, rather than relying only on tests for the depth-only constructor.

## Plan

- [x] Add coverage for zero and negative limits through `NewWithMaxDepthAndSystemNameResolver`.
- [x] Use 257 nested source composites to prove both values select the 256-level safe default.
- [x] Keep tests grouped in `parser/parser_test.go`.
- [ ] Execute Parser tests and observe current-source CI before marking validation complete.

## Validation

CI #3505 was still queued when this increment began; no test pass is claimed.
