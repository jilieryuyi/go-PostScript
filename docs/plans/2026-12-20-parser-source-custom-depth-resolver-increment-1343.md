# Increment 1343 — Source parsing with custom depth and Resolver

Date: 2026-12-20
Target branch: `main`
Base: current `main` after Increment 1342

## Rationale

The token-based API now combines a custom nesting limit and a system-name Resolver, but callers using the source convenience API still cannot configure both. Add the matching source-level API and preserve the existing resolver entry point's default behavior.

## Plan

- [x] Add `ParseSourceWithMaxDepthAndSystemNameResolver(source, maxDepth, resolver)`.
- [x] Delegate `ParseSourceWithSystemNameResolver` using the unchanged default depth 256.
- [x] Test nested source/BOS boundary rejection, successful resolution at the configured limit, and no callbacks after lexical failure.
- [x] Keep tests grouped in `parser/parser_test.go`.
- [ ] Run Parser tests and inspect current-source CI before completing validation.

## Validation

CI #3506 was queued at the start of this increment. No test pass is claimed.
