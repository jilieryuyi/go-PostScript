# Increment 1018 — Empty and comment-only Parser inputs

Date: 2026-12-20
Branch: `main`
Base: `06d2ed5bff440ab857a8a9b28c5d416ea952757a`

## Goal
Cover the Parser's empty-program boundary when the Lexer receives empty input, whitespace-only input, comment-only input, and comments separated by supported line endings.

## Scope
- Add one table-driven Lexer-to-Parser integration test in `parser/parser_test.go`.
- Assert Lexer emits exactly one EOF token with the expected byte offset and source coordinates.
- Assert Parse succeeds with a non-nil Program containing zero AST nodes.
- Keep the test grouped with existing Parser integration tests; do not create a new test file.
- Make no production change unless the test exposes a defect.

## Checklist
- [x] Inspect current main, Increment 1017 status/CI, Lexer comment-ending behavior, and Parser empty-stream traversal.
- [x] Archive plan before implementation.
- [x] Add table-driven empty/whitespace/comment-only integration coverage.
- [ ] Run gofmt, focused Parser tests, full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [x] Inspect CI: CI for test commit `e1d2766c233877bce3b6049ceda3c4bdf6915281`: Go CI #3082 (`50512217213`) is pending with zero jobs allocated; Runner Diagnostic #2696 (`50512217182`) is queued with one queued job and no logs/steps. Combined status has no entries. No executable test output is available; no pass is claimed.
- [x] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this plan with implementation outcome.

## Guardrails
- Preserve existing PostScript whitespace/comment semantics.
- EOF positions are checked against exact source byte length and one-based coordinates.
- No unrelated Lexer or Parser changes.

Test commit: `e1d2766c233877bce3b6049ceda3c4bdf6915281`.
- [ ] Executable validation pending; no test pass is claimed.
