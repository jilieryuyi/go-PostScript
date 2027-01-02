# Increment 1004 — Parser validation helper contract tests

Date: 2026-12-20
Branch: `main`
Base: `fb4a4402e3717b4daa2450073cb9218e6b353df1`

## Goal

Strengthen the Parser's validation-helper regression coverage without changing production behavior. Keep all Parser tests in the existing `parser/parser_test.go` file.

## Scope

- Add direct table-driven contract tests for token-kind, coordinate, source-span, structural-payload, finite-real, homogeneous-number-array, and atom-payload validators.
- Cover normal, boundary, and malformed values, including the special CRLF boundary rule.
- Do not change Parser implementation unless a test exposes a reproducible defect.
- Let the source/test commit trigger Go CI and Runner Diagnostic workflows; inspect actual job logs and artifacts before claiming validation.

## Checklist

- [x] Inspect current `main`, existing Parser validation code, and test-file organization.
- [x] Confirm prior Go CI #3057 and Runner Diagnostic #2671 have not yielded usable logs or artifacts.
- [x] Add focused helper-contract tests to `parser/parser_test.go` in commit `61175f5da8ed541cb1fe30a59544c7746c5de581`.
- [ ] Run focused Parser tests and full Go test suite on a runner; record exact outcomes.
- [ ] Inspect Parser/Lexer coverage, race, fuzz, and vet results; fix confirmed issues.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

## Guardrails

- Never mark tests as passed without runner evidence.
- A queued/pending workflow is neither a pass nor a code failure.
- Keep same-module tests consolidated; do not add another Parser test file.
- CI infrastructure delays do not block safe, evidence-based test development.
