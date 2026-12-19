# Increment 913 — Bound BOS AST expansion for shared object graphs

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Prevent a compact, deeply shared BOS DAG from causing unbounded repeated AST expansion despite the existing nesting-depth guard.

## Design
- Introduce a documented internal per-BOS materialized-node budget (1,048,576 nodes).
- Count every materialized node, including cycle-closing array nodes.
- Share one budget across all roots in each full preflight traversal and across all roots in final AST construction.
- Preserve the existing helper signature as a compatibility wrapper for internal tests/callers; route parser work through a budget-aware helper.
- Fail with a SyntaxError before resolver callbacks if preflight expansion exceeds the budget.
- Keep regression tests in parser/parser_test.go.

## Acceptance
- [x] Plan archived before implementation.
- [ ] A compact layered DAG that expands beyond the budget is rejected promptly.
- [ ] Budget rejection occurs before Resolver callbacks and leaves parser state unchanged.
- [ ] Existing cycle and shared-reference semantics remain intact.
- [ ] Runtime validation and CI outcome recorded honestly.

## Completion
- Production implementation: pending.
- Regression source: pending.
- Runtime validation: pending.
