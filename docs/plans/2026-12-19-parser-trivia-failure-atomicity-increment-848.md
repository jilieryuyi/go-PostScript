# Increment 848 — trivia-aware top-level failure atomicity

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Verify that comments and mixed line endings before a malformed top-level token do not shift the diagnostic location or allow a partially parsed Program to escape through the public source API.

## Plan
- [x] Archive this plan before implementation.
- [x] Add a table-driven integration test to existing `parser/parser_test.go`; no new test file.
- [x] Exercise malformed tokens after leading trivia, after a completed atomic root, and after a completed composite root.
- [x] Compare the public parser diagnostic with the lexer-produced Illegal token position.
- [x] Assert nil Program and stable error classification/message.
- [x] Incrementally updated `DEVELOPMENT_PLAN.md` and `DEVELOPMENT_STATUS.md`.
- [ ] Run available formatting/tests and report unexecuted checks honestly.

## Acceptance
- Every malformed case returns no partial Program.
- Error position equals the offending token's original lexer position despite comments/newlines.
- Test remains grouped in `parser/parser_test.go`.
