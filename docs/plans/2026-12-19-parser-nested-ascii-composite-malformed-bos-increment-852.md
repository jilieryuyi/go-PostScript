# Increment 852 — malformed BOS inside an ASCII composite

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Add a source-level regression for a malformed BOS nested inside an ASCII composite, after an earlier valid top-level root. Verify the nested parse failure is attributed to the BOS envelope and the parser does not publish a partial Program.

## Plan
- [x] Archive this plan before implementation.
- [x] Add one deterministic test to existing `parser/parser_test.go`; no new test file.
- [x] Build source containing a valid top-level ASCII root, an ASCII array with a valid child, then a malformed BOS record.
- [x] Assert nil Program, exact SyntaxError message, and the BOS envelope's byte/line/column position.
- [x] Incrementally updated `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_STATUS.md`.
- [ ] Report formatting, Go tests, and CI only when actually observed.

## Acceptance
- Nested malformed BOS fails the whole source parse; no earlier root or partial array is returned.
- Error location is the nested BOS envelope start.
- Test remains in the existing Parser test file.
