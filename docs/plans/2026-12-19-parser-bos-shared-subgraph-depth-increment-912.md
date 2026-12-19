# Increment 912 — Shared BOS subgraphs across unequal nesting paths

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Verify that a shared BOS array record is checked against the depth of every reference path, not only the shallowest or first path that reaches it.

## Scope
- Add deterministic grouped parser regression cases where two top-level roots reach one shared nested array at different depths.
- Exercise shallow-first traversal followed by a deeper path that exceeds maxDepth, and the exact accepted boundary.
- Verify rejection occurs during preflight, before Resolver callbacks or parser cursor advancement.
- Keep tests in parser/parser_test.go; preserve existing cycle/shared-reference fuzz coverage.

## Acceptance
- [x] Plan archived before implementation.
- [ ] Shallow-first shared subgraph is still rejected when a later path exceeds maxDepth.
- [ ] The same graph succeeds at the exact configured depth boundary.
- [ ] Resolver is not called on preflight failure and parser state is unchanged.
- [ ] Runtime validation and CI outcome recorded honestly.

## Completion
- Production behavior: pending audit; do not change unless regression exposes a defect.
- Regression source: pending.
- Runtime validation: pending.
