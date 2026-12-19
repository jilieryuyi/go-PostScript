# Increment 868 — Verify BOS depth preflight suppresses Resolver side effects

Date: 2026-12-19  
Branch: main  
Status: **Implementation complete; runtime validation pending**

## Goal
Extend the callback-safety boundary beyond malformed payloads: a valid encoded name must not trigger Resolver callbacks if a later top-level BOS root fails the nested-array depth limit.

## Plan
- [x] Archive this plan before implementation.
- [x] Add a focused regression in the existing Parser test function using a valid Type 3 name followed by a nested Type 9 chain that exceeds the configured maximum depth.
- [x] Assert the parse returns the existing depth SyntaxError, no partial Program, and zero Resolver calls.
- [x] Add a valid boundary counterpart to ensure the same shape succeeds at the exact allowed depth and preserves callback order.
- [x] Keep all tests grouped in parser/parser_test.go; do not add a new test file.
- [x] Update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and docs/DEVELOPMENT_LOG.md incrementally.
- [x] Inspect CI/runner results; do not let infrastructure failures block development.
- [x] Report runtime test/gofmt status without unsupported pass claims.

## Acceptance
- Depth failure in a later BOS root occurs before any Resolver callback.
- The exact depth boundary remains accepted and valid names resolve in sequence order.
- Existing cycle/shared-reference semantics are unchanged.
