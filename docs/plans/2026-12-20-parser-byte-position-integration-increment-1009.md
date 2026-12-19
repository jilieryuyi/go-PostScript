# Increment 1009 — Parser byte-oriented source-position integration

Date: 2026-12-20
Branch: `main`
Base: `70764cb2e5e775e06127207e4cbe414db9631cf3`

## Goal

Add end-to-end Parser regressions that exercise source positions produced by the real Lexer for non-ASCII UTF-8 bytes and line-ending variants. The Parser's coordinate contract is byte-oriented: Lexer advances columns per source byte, while CRLF is one line transition occupying two byte offsets.

## Scope

- Add one focused integration test to the existing `parser/parser_test.go`.
- Cover a UTF-8 multi-byte name followed by another token on the same line; assert exact token byte offsets and byte-based columns.
- Cover LF, CR, and CRLF token boundaries; assert exact positions and successful parsing.
- Cover CRLF trailing trivia / EOF position where relevant.
- Do not alter production code unless an integration case exposes a reproducible defect.
- No new test file.

## Checklist

- [x] Confirm current `main` HEAD and inspect Lexer position advancement plus Parser preflight rules.
- [x] Archive this plan before implementation.
- [ ] Add table-driven Lexer-to-Parser position integration regressions to `parser/parser_test.go`.
- [ ] Correct production behavior only if a test exposes a real incompatibility.
- [ ] Run gofmt, focused Parser tests, full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [ ] Inspect fresh Go CI and runner diagnostic jobs/logs.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` with exact commits and outcomes.

## Guardrails

- Keep Parser tests in `parser/parser_test.go`.
- Preserve byte-oriented Lexer semantics; do not convert columns to Unicode rune counts.
- Preserve CRLF as one line transition and two consumed bytes.
- No production change without a failing regression.
- No runtime validation claim without actual execution output.
