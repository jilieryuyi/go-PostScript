# Increment 855 — multi-root deep nested BOS failure and cached error

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Cover the combined case not isolated by existing tests: multiple already-parsed source roots followed by a malformed BOS nested inside three ASCII composite levels. Verify rollback to the failing root, stable innermost diagnostic, and identical cached error on repeated Parse calls.

## Plan
- [x] Archive this plan before implementation.
- [x] Add one deterministic regression to existing `parser/parser_test.go`.
- [x] Tokenize a source with prior roots and a deeply nested malformed BOS; construct Parser from those tokens.
- [x] Assert nil Program, rollback cursor at the failing root, zero depth, exact SyntaxError source position.
- [x] Assert repeated Parse returns the same cached error and leaves parser state unchanged.
- [x] Updated cumulative development plan and status.
- [ ] Keep runtime validation unchecked unless actually executed.

## Acceptance
- No partial Program is published despite valid earlier roots.
- Parser cursor returns to the start of the failing top-level composite; nesting depth is zero.
- Repeated Parse returns the identical cached error object.
- No new test file is created.
