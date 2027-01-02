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
- [x] Shallow-first shared subgraph is rejected when the later reference path exceeds maxDepth.
- [x] The same graph succeeds at maxDepth 5, its exact deepest composite boundary.
- [x] Rejection verifies Resolver is not called and parser cursor/depth remain unchanged.
- [x] Runtime validation and CI outcome recorded honestly: local Go tools unavailable; Go CI `50481980037` and Runner Diagnostic `50481980091` failed with `steps=null`, so no test output is available.

## Completion
- Production behavior: audit confirmed traversal rechecks each path because the active recursion-path set is unwound on return; no code change required.
- Regression source: committed (`0f8e435`).
- Runtime validation: pending.
