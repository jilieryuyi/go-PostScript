# Increment 851 — late malformed BOS source atomicity

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Add a source-level regression proving that a malformed later BOS envelope invalidates the complete ParseSource result even when earlier BOS and ASCII roots were valid. Verify the error points to the malformed envelope and no partial Program is published.

## Plan
- [x] Archive this plan before implementation.
- [x] Add one deterministic test to existing `parser/parser_test.go`; do not create another test file.
- [x] Build a valid BOS root, an ASCII root, then a second BOS with an unsupported record type and trailing ASCII.
- [x] Assert ParseSource returns nil Program and the expected SyntaxError message/position.
- [x] Incrementally updated `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_STATUS.md`.
- [ ] Report formatting, Go tests, and CI only if actually observed.

## Acceptance
- Earlier valid roots are not returned as a partial Program.
- The malformed second BOS is the reported error location.
- Existing module test grouping is preserved.
