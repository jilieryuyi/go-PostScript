# Increment 1017 — Parser integration across comments and mixed newlines

Date: 2026-12-20
Branch: `main`
Base: `b8a1a01b5de9a7f64e454a77e80fdb8739662813`

## Goal
Verify that line comments are skipped without corrupting Lexer token positions, Parser acceptance, AST source spans, or EOF coordinates across CR, LF, and CRLF.

## Scope
- Add one table-driven integration regression to the existing `parser/parser_test.go`.
- Use real Lexer output for a source containing comments terminated by lone CR, LF, and CRLF.
- Include a trailing comment without a final line ending and assert the exact EOF location.
- Assert exact token and AST values, byte offsets, line/column coordinates, and top-level node count.
- Do not add a new test file; change production code only if the regression exposes a reproducible defect.

## Checklist
- [x] Inspect current main, Increment 1016 plan, Parser source-order validation, and grouped Parser integration tests.
- [x] Archive this plan before implementation.
- [x] Add comment/newline/EOF integration coverage in `parser/parser_test.go`.
- [ ] Run gofmt, focused Parser tests, full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [x] Inspect CI for test commit `8c7fff437d4ab986f666aa6dcf5752f2fda7cda8`: Go CI #3080 (`50512017235`) is pending with zero jobs allocated; Runner Diagnostic #2694 (`50512017222`) is queued with one queued job and no logs/steps. No test output or conclusion is available.
- [x] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this plan with implementation outcome; CI and executable validation remain pending.

- Test commit: `8c7fff437d4ab986f666aa6dcf5752f2fda7cda8`.
- [ ] Executable validation pending; no test pass is claimed.
- CI refresh: Go CI #3080 (`50512017235`) pending with zero jobs; Runner Diagnostic #2694 (`50512017222`) queued with one queued job and no logs/steps. Combined status has no entries.

## Guardrails
- Preserve PostScript line-comment semantics: comments end at CR, LF, or CRLF.
- Do not change Lexer or Parser behavior unless the integration test proves a defect.
- Keep related Parser tests consolidated in `parser/parser_test.go`.
