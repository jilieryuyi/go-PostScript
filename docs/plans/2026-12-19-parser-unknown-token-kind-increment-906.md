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
- [x] Unknown token kinds rejected during complete-stream preflight before parsing or Resolver callbacks.
- [x] Tests remain grouped in parser/parser_test.go; no new test file.
- [x] Focused/full Go tests and race tests explicitly recorded unavailable through the current GitHub editing connection; no pass claim.
- [x] No workflow run was returned for the regression-test commit; recorded as unavailable, and development is not blocked.

## Completion
- Production implementation: committed (`50fcdac`).
- Regression source: committed (`e740ce8`).
- Runtime validation: pending; no local Go runtime is exposed through the GitHub editing connection.
