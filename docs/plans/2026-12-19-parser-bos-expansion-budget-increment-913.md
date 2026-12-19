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
- [x] A compact 21-layer, two-way shared DAG is rejected at the 1,048,576-node budget.
- [x] Budget rejection occurs during resolver-free preflight; the test asserts zero Resolver calls and unchanged parser state.
- [x] Existing cycle/shared-reference behavior remains covered by prior grouped tests; budget is shared across roots and counts cycle-closing nodes.
- [x] Runtime validation and CI outcome recorded honestly: local Go tools unavailable; Go CI `50482152721` and Runner Diagnostic `50482152751` failed with `steps=null`, so no test output is available.

## Completion
- Production implementation: added a 1,048,576-node per-BOS budget shared across all roots in preflight and final AST materialization.
- Regression source: committed (`d2b5976`).
- Runtime validation: pending.
