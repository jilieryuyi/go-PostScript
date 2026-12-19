# Increment 915 — BOS multi-root budget and Resolver side effects

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Verify that BOS preflight and materialization enforce a single expansion budget across top-level roots, and that a budget failure is detected before invoking any caller-provided Resolver.

## Scope
- Add a compact shared-subgraph fixture where each root is individually below the expansion limit but the combined expansion exceeds it.
- Assert the aggregate preflight fails, Resolver callback count remains zero, and parser cursor/depth are unchanged.
- Audit the final materialization path against the preflight path: both must traverse the same roots in the same order and count cycle-closing nodes consistently.
- Keep tests grouped in parser/parser_test.go and update this plan incrementally.

## Acceptance
- [x] Plan archived before implementation.
- [ ] Multi-root aggregate-budget regression proves a shared global budget.
- [ ] Resolver is not invoked before aggregate budget validation succeeds.
- [ ] Existing depth, cycle, and exact-boundary regressions remain unchanged.
- [ ] Runtime validation and CI outcome recorded honestly.

## Completion
- Implementation: pending.
- Regression source: pending.
- Runtime validation: pending.
