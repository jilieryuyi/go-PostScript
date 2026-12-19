# Increment 853 — malformed BOS nested in array and dictionary

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Exercise a malformed BOS at the deepest level of an ASCII array → dictionary nesting. Confirm all enclosing composite frames roll back, no partial Program is published, and the error remains anchored at the inner BOS envelope.

## Plan
- [x] Archive this plan before implementation.
- [x] Add one deterministic source-level test to existing `parser/parser_test.go`.
- [x] Construct a valid top-level root, then an array containing a dictionary whose value is a malformed BOS record.
- [x] Assert nil Program, exact SyntaxError message, and exact nested BOS byte/line/column.
- [x] Incrementally updated `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_STATUS.md`.
- [ ] Report formatting, Go tests, and CI only when actually observed.

## Acceptance
- Failure in the dictionary value aborts the entire source parse.
- Error location is the nested BOS envelope start.
- No new test file is created.
