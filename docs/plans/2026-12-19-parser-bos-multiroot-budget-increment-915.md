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
- [x] Multi-root aggregate-budget regression: each root expands to 1,048,575 nodes individually, but their combined expansion exceeds the single 1,048,576-node budget.
- [x] Resolver callback count remains zero when the second root causes aggregate preflight failure.
- [x] Existing depth, cycle, single-root shared-DAG, and exact-boundary regressions remain unchanged; new test is grouped in parser/parser_test.go.
- [x] CI outcome recorded honestly: Go CI `50482436615` and Runner Diagnostic `50482436689` failed with `steps=null`; no test output is available. Local Go tooling remains unavailable.

## Completion
- Implementation: no production change required; current preflight and final materialization both share one counter across top-level roots.
- Regression source: committed in `b20edea`.
- Runtime validation: pending.
