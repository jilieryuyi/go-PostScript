# Increment 1016 — Parser integration across mixed newline sequences

Date: 2026-12-20
Branch: `main`
Base: `56c903fcf3279072efd6621a9c22ed4be85deb3a`

## Goal
Validate Parser acceptance and AST source spans against Lexer-produced positions across LF, CR, CRLF, repeated line endings, and EOF.

## Scope
- Add one grouped integration regression to `parser/parser_test.go`.
- Generate tokens through the real Lexer, then parse those tokens.
- Assert exact token offsets, one-based line/column positions, AST token preservation, and stable EOF boundary.
- Include synthetic invalid cross-line coordinate deltas that cannot fit within their byte-offset distance.
- No separate test file; change production code only if a reproducible defect appears.

## Checklist
- [x] Inspect Lexer newline advancement and Parser coordinate-delta rules.
- [x] Archive plan before implementation.
- [ ] Add mixed-newline Lexer-to-Parser integration cases in `parser/parser_test.go`.
- [ ] Add negative cross-line delta validation cases.
- [ ] Apply minimal production correction only if tests expose a defect.
- [ ] Run gofmt, focused/full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [ ] Inspect current CI workflow runs and job/log state.
- [ ] Update development plan, status, log, and this plan with exact outcomes.

## Guardrails
- Preserve the Lexer rule that CRLF is one line break over two bytes; lone CR and LF each advance one line.
- Assert source spans from real Lexer output rather than guessing Parser behavior.
- Keep Parser tests in the existing module test file.
