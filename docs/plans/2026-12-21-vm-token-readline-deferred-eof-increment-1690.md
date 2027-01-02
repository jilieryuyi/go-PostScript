# Increment 1690 — Token to readline at deferred EOF after CR

Date: 2026-12-21
Branch: `main`
Base: `e8180c8f8e81bd4d5b35d2266b00d22a08e5fa72`

## Goal
Verify that token consumes a CR delimiter without prematurely observing a deferred EOF, and that a subsequent readline observes EOF, returns an empty unterminated line, and closes the file exactly once.

## Scope
- Use the existing chunked terminal reader to return the final CR byte together with deferred EOF.
- Execute `token` on the stream and verify the token and true result while the file remains open.
- Execute `readline` on the same file and verify empty string / false plus exactly-once close.
- Keep the regression in `vm/vm_test.go`.

## Checklist
- [x] Add token-to-readline deferred-EOF regression.
- [x] Assert the fixture contains an actual CR byte.
- [x] Verify token success does not eagerly close the stream.
- [x] Verify readline observes deferred EOF and closes exactly once.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates.
- [ ] Reconcile hosted CI and repair evidenced failures.

## Guardrails
- Do not mistake literal backslash text for CR.
- Preserve token result and stream lifecycle across mixed operators.
