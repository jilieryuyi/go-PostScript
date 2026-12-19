# Increment 867 — Preflight complete BOS sequences before resolver callbacks

Date: 2026-12-19  
Branch: main  
Status: **Plan archived; implementation in progress**

## Goal
Prevent partial caller-controlled Resolver side effects when a BOS sequence contains an early valid system name followed by a malformed later object. Validate the complete expanded BOS object graph before materializing any AST node with Resolver callbacks enabled.

## Plan
- [x] Archive this plan before implementation.
- [ ] Add a callback-free preflight pass over all top-level BOS objects, using the same depth, cycle, reference-range, and payload validation rules as materialization.
- [ ] Run Resolver-enabled AST materialization only after the entire preflight succeeds.
- [ ] Extend the existing Parser BOS resolver regression in parser/parser_test.go: a valid early Type 3 name followed by malformed Type 6 payload must fail with zero Resolver calls.
- [ ] Preserve valid shared-reference per-expanded-occurrence resolution semantics.
- [ ] Keep tests grouped in the existing Parser test file; create no new test file.
- [ ] Incrementally update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and docs/DEVELOPMENT_LOG.md.
- [ ] Inspect CI/runner status; failures do not block subsequent development.
- [ ] Report gofmt and runtime test status accurately; do not claim unexecuted tests passed.

## Acceptance
- Any malformed object anywhere in a BOS sequence is detected before the first Resolver callback.
- Valid BOS sequences preserve AST shape, callback order, shared-reference expansion behavior, and depth/cycle rules.
- Existing Parser tests remain grouped in parser/parser_test.go.
- No unverified test or coverage claims.
