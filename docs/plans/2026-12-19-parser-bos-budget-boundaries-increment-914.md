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
- [ ] Exact budget boundary succeeds and the next node fails.
- [ ] Orphan-record validation does not consume reachable-tree expansion budget.
- [ ] Reachable shared-DAG budget and Resolver preflight protections remain.
- [ ] Runtime validation and CI outcome recorded honestly.

## Completion
- Implementation: pending.
- Regression source: pending.
- Runtime validation: pending.
