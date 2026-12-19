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
- [x] Add mixed-newline Lexer-to-Parser integration coverage in `parser/parser_test.go`, asserting exact token and AST spans across repeated LF, lone CR, and CRLF sequences.
- [x] Add negative cases rejecting token and inter-token coordinate jumps whose line delta exceeds the available byte-offset delta.
- [x] No production correction: the existing offset-versus-line-delta guard rejects impossible cross-line movements.
- [ ] Run gofmt, focused/full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [x] Inspect CI for test commit `76b8aa8a02a4dfd49ecaa78c60b0d46a87abbcae`: no workflow runs and no combined-status entries were returned.
- [ ] Update development plan, status, log, and this plan with exact outcomes.

## Guardrails
- Preserve the Lexer rule that CRLF is one line break over two bytes; lone CR and LF each advance one line.
- Assert source spans from real Lexer output rather than guessing Parser behavior.
- Keep Parser tests in the existing module test file.
