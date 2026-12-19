# Increment 1031 — Form Feed comments combined with mixed line endings in nested composites

Date: 2026-12-20
Branch: `main`
Base: `ef555b9523717c7710ee874333dee75cfa039c0d`

## Goal
Add a targeted regression for the interaction between Form Feed comment termination and CRLF/bare-CR line tracking inside nested composites. Existing tests cover mixed newline positions and Form Feed comments separately; this increment combines them in one parser integration path.

## Scope
- Add one test to `parser/parser_test.go`; keep module tests grouped.
- Exercise Array → Procedure nesting, an FF-terminated comment, a token immediately after FF, CRLF within the Procedure, and bare CR after the Array.
- Validate Lexer token kinds/text, byte offsets, line/column positions, EOF, and the corresponding recursive AST.
- No production change unless a reproducible regression is exposed.

## Checklist
- [x] Inspect existing mixed-newline, nested-trivia, Form Feed, and nested-EOF coverage.
- [x] Archive the plan before implementation.
- [ ] Add the combined FF + CRLF + CR nested parser regression.
- [ ] Review Go fixture escaping and independently verify expected source coordinates.
- [ ] Inspect CI and record actual run/job states without claiming unavailable tests passed.
- [ ] Update this plan, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_PLAN.md`.
- [ ] Run gofmt and focused/full tests when an execution runner is available.
