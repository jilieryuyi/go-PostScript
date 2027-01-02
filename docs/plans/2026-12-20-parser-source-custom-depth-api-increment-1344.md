# Increment 1344 — Source parser custom-depth convenience API

Date: 2026-12-20
Target branch: `main`
Base: current `main` after Increment 1343

## Rationale

Increment 1343 added a source API combining custom depth and a system-name Resolver. Callers that only need a custom nesting limit should not need to supply a nil Resolver or use the token-based API.

## Plan

- [x] Add `ParseSourceWithMaxDepth(source, maxDepth)`.
- [x] Keep `ParseSource(source)` behavior unchanged by delegating with default depth 256.
- [x] Test depth rejection, exact accepted boundary, and non-positive fallback behavior.
- [x] Keep source API tests grouped in `parser/parser_test.go`.
- [ ] Observe CI execution for the final commit; test validation remains pending until a runner executes it.

## Validation

CI #3509 was queued at the start of this increment. No test pass is claimed.
