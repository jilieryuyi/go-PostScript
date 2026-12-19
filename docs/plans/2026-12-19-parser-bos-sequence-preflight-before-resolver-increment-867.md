# Increment 867 — Preflight complete BOS sequences before resolver callbacks

Date: 2026-12-19  
Branch: main  
Status: **Implementation complete; runtime validation pending**

## Goal
Prevent partial caller-controlled Resolver side effects when a BOS sequence contains an early valid system name followed by a malformed later object. Validate the complete expanded BOS object graph before materializing any AST node with Resolver callbacks enabled.

## Plan
- [x] Archive this plan before implementation.
- [x] Add a callback-free preflight pass over all top-level BOS objects, using the same depth, cycle, reference-range, and payload validation rules as materialization.
- [x] Run Resolver-enabled AST materialization only after the entire preflight succeeds.
- [x] Extend the existing Parser BOS resolver regression in parser/parser_test.go: a valid early Type 3 name followed by malformed Type 6 payload must fail with zero Resolver calls.
- [x] Preserve valid shared-reference per-expanded-occurrence resolution semantics.
- [x] Keep tests grouped in the existing Parser test file; create no new test file.
- [x] Incrementally update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and docs/DEVELOPMENT_LOG.md.
- [x] Inspect CI/runner status; failures do not block subsequent development.
- [x] Report gofmt and runtime test status accurately; do not claim unexecuted tests passed.

## Acceptance
- Any malformed object anywhere in a BOS sequence is detected before the first Resolver callback.
- Valid BOS sequences preserve AST shape, callback order, shared-reference expansion behavior, and depth/cycle rules.
- Existing Parser tests remain grouped in parser/parser_test.go.
- No unverified test or coverage claims.
