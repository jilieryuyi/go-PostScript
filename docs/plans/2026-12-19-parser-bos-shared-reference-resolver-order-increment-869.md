# Increment 869 — Verify Resolver order across shared BOS reference expansion

Date: 2026-12-19  
Branch: main  
Status: **Implementation complete; runtime validation pending**

## Goal
Lock down the observable Resolver contract for shared BOS array-reference graphs: preflight must remain callback-free, and the materialization pass must resolve names in deterministic depth-first AST expansion order, including once per expanded occurrence.

## Plan
- [x] Archive this plan before implementation.
- [x] Add a regression to an existing Parser test function: two top-level roots share one nested array containing Type 3 and Type 6 encoded names.
- [x] Assert exact Resolver index order and occurrence count across both expanded roots.
- [x] Assert the two expanded AST branches contain the corresponding resolved values and preserve Type 6 token kind.
- [x] Keep tests grouped in parser/parser_test.go; create no new test file.
- [x] Update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and docs/DEVELOPMENT_LOG.md incrementally.
- [x] Inspect CI/runner status; infrastructure failures do not block development.
- [x] Report formatting and runtime test status accurately; do not claim unexecuted tests passed.

## Acceptance
- The callback sequence matches depth-first expanded AST order, with repeated shared references resolved per occurrence.
- Both roots are fully materialized and independent.
- No Resolver callback occurs during the preflight pass.
