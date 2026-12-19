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
- [x] Add the combined FF + CRLF + CR nested parser regression in the existing `parser/parser_test.go`.
- [x] Review Go fixture escaping and independently verify expected source coordinates byte-by-byte: FF is byte `0x0c` and does not advance the line; CRLF advances once; bare CR advances once.
- [x] Inspect CI for test commit `2827f9d8a3d8d83b6cc2a97746ef104907cab8f0`: Go CI #3100 (`50514597534`) is pending with no jobs allocated; Runner Diagnostic #2714 (`50514597569`) is queued with one queued job and no steps/logs. No test result is available.
- [x] Update this plan, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_PLAN.md`.
- [ ] Run gofmt and focused/full tests when an execution runner is available; the current GitHub editing connection provides no local Go execution runner.
