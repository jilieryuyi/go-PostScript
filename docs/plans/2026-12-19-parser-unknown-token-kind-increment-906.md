# Increment 906 — Reject unknown token kinds during Parser preflight

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Reject externally constructed Token values whose Kind is outside the lexer's declared token-kind range before structural parsing or resolver callbacks.

## Scope
- Add a complete-stream token-kind validation helper.
- Run kind validation in the existing source-order preflight.
- Preserve the existing handling of the declared Illegal token (it remains a positioned parser error).
- Add grouped table-driven regressions in parser/parser_test.go for unknown high-valued kinds, including rollback and cached-error identity.
- Do not add a separate test file.

## Acceptance
- [x] Plan archived before implementation.
- [ ] Unknown token kinds rejected before parsing or Resolver callbacks.
- [ ] Tests remain grouped in parser/parser_test.go.
- [ ] Focused/full Go tests and race tests executed, or explicitly recorded unavailable.
- [ ] CI outcome recorded without blocking independent work.

## Completion
- Production implementation: pending.
- Regression source: pending.
- Runtime validation: pending.
