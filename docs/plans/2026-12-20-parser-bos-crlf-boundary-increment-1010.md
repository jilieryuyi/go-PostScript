# Increment 1010 — BOS opaque payload CRLF boundary integration

Date: 2026-12-20
Branch: `main`
Base: `5a1a78f247f60192b267c4a59f0ad3e6f4daeb24`

## Goal

Add a deterministic Parser integration regression for a CRLF pair split across an opaque Binary Object Sequence (BOS) payload boundary. The payload ends with CR and the following PostScript whitespace begins with LF. The Lexer must count both bytes but one physical line transition; the Parser must accept the resulting one-byte offset / zero-column-delta boundary and preserve the AST token spans.

## Scope

- Add one deterministic integration test in existing `parser/parser_test.go`.
- Construct a minimal BOS envelope with one inline string payload ending in CR, followed by LF and an ordinary integer token.
- Assert exact BOS start/end, following token start/end, EOF position, parsed node ordering, payload bytes, and AST span preservation.
- Keep the existing fuzz test; this test provides a stable regression seed independent of fuzz execution.
- No production change unless the deterministic test exposes a reproducible defect.
- No new test file.

## Checklist

- [x] Confirm current `main` HEAD and inspect Parser CRLF delta allowance, Lexer opaque advancement, and existing fuzz coverage.
- [x] Archive this plan before implementation.
- [ ] Add deterministic BOS CRLF split-boundary integration regression to `parser/parser_test.go`.
- [ ] Apply production correction only if the new regression exposes a concrete bug.
- [ ] Run gofmt, focused Parser tests, full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [ ] Inspect fresh Go CI and runner diagnostic jobs/logs.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` with exact commits and outcomes.

## Guardrails

- Keep Parser tests in `parser/parser_test.go`.
- Preserve byte offsets and one-line CRLF accounting.
- Do not duplicate or replace existing fuzz coverage.
- No runtime validation claim without actual execution output.
