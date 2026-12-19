# Increment 1032 — Form Feed comment boundary before a nested mismatched closer

Date: 2026-12-20
Branch: `main`
Base: `4ef48b9c7c179c0aeeeec7d929a7121c0c14dd84`

## Goal
Cover the interaction between Form Feed comment termination and nested delimiter ownership on the parser error path. Existing coverage separately exercises Form Feed comments and crossed nested closers, but this specific boundary combination is not present.

## Scope
- Add one focused regression to the existing `parser/parser_test.go`.
- Source nests Array → Procedure → Dictionary; an FF-terminated comment is followed by an Array closer while Dictionary is innermost.
- Assert the lexer emits the closer after the FF boundary, parser reports that exact mismatched closer and its source position, and failure rollback/cached repeated Parse state remain stable.
- No production change unless the regression exposes a reproducible defect.

## Checklist
- [x] Inspect existing crossed-closer, nested delimiter ownership, rollback/cache, and Form Feed tests.
- [x] Archive this plan before implementation.
- [ ] Add the nested mismatched-closer-after-Form-Feed regression in `parser/parser_test.go`.
- [ ] Review fixture escaping, offending token, exact diagnostic position, and parser state assertions.
- [ ] Inspect CI and record real job states; do not claim tests pass without execution output.
- [ ] Update this plan, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_PLAN.md`.
- [ ] Run gofmt and focused/full tests when a Go runner is available.
