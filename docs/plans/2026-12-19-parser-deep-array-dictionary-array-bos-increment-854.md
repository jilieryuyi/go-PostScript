# Increment 854 — malformed BOS at three nested ASCII composite levels

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Extend source-level malformed-BOS rollback coverage from array → dictionary to array → dictionary → array, without duplicating lower-level parser rollback tests.

## Plan
- [x] Archive this plan before implementation.
- [x] Add one deterministic test to existing `parser/parser_test.go`.
- [x] Place malformed BOS as an element of the innermost array, itself the value of a dictionary inside an outer array.
- [x] Assert full ParseSource atomicity and exact inner BOS source position.
- [x] Updated the cumulative development plan and status.
- [ ] Leave runtime validation unchecked unless actually executed.

## Acceptance
- No partial Program is returned.
- SyntaxError identifies the unsupported BOS record at the exact byte/line/column.
- No new test file is created.
