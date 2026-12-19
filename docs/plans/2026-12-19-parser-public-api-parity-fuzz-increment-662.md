# Increment 662 — Parser public API end-to-end parity fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned; implementation pending
- Module: `parser`
- Scope: fuzz the complete `ParseSource` API and compare it with the explicit Lexer → Parser pipeline.
- Test placement: extend `parser/parser_test.go`; do not add another test file.
- Production changes: only if a reproducible public-API inconsistency is found.
- Acceptance criteria:
  - [ ] Seed valid nested ASCII composites, malformed delimiters, truncated binary tokens, valid BOS, homogeneous arrays, and mixed ASCII/binary sources.
  - [ ] Bound arbitrary input to 512 bytes.
  - [ ] Compare `ParseSource` and `lexer.New(source).All()` followed by `New(tokens).Parse()`.
  - [ ] Require lexical errors to remain `*lexer.LexError` and structural errors to remain `*SyntaxError`.
  - [ ] Require nil program on failures and structurally identical ASTs on success.
  - [ ] Check successful AST node-kind/token-kind consistency and bounded depth.
  - [ ] Keep target in `parser/parser_test.go`; no extra test file.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual gofmt, focused/full tests, fuzz, and coverage status without claiming unexecuted checks.
- CI policy: CI/runner failures do not block subsequent independent increments.
