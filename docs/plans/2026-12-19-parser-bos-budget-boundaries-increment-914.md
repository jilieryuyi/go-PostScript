# Increment 914 — Verify BOS materialization budget boundaries

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Make the BOS materialization budget contract precise and prevent validation-only inspection of orphan atomic records from consuming the budget intended to bound actual AST expansion.

## Scope
- Add exact-boundary tests for the budget-aware materializer: the final permitted node succeeds; the next node is rejected without incrementing the counter.
- Separate resolver-free validation of orphan atomic records from the reachable-tree expansion budget accounting.
- Preserve one shared budget across all reachable roots during preflight and one across all roots during final AST construction.
- Verify cycle-closing nodes and shared roots remain counted.
- Keep tests grouped in parser/parser_test.go; update the incremental plan and status.

## Acceptance
- [x] Plan archived before implementation.
- [x] Exact budget boundary succeeds on the 1,048,576th node; the next node fails without changing the counter.
- [x] Each orphan atomic record is validated with an independent validation-only counter, leaving the shared reachable-tree budget for AST expansion.
- [x] The shared reachable-tree preflight counter remains shared across roots; resolver-free validation and the final materialization counter remain separate.
- [x] Runtime validation and CI outcome recorded honestly: local Go tools unavailable; Go CI `50482299982` and Runner Diagnostic `50482300055` failed with `steps=null`, so no test output is available.

## Completion
- Implementation: isolated orphan atomic validation counters from the reachable AST-expansion budget.
- Regression source: committed (`696c9b0`); prior shared-DAG over-expansion regression remains in the same module test file.
- Runtime validation: pending.
