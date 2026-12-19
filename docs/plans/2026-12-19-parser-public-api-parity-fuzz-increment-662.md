# Increment 662 — Parser public API end-to-end parity fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Scope: fuzz the complete `ParseSource` API and compare it with the explicit Lexer → Parser pipeline.
- Test placement: extend `parser/parser_test.go`; do not add another test file.
- Production changes: only if a reproducible public-API inconsistency is found.
- Acceptance criteria:
  - [x] Seed valid nested ASCII composites, malformed delimiters, truncated binary tokens, valid BOS, homogeneous arrays, and mixed ASCII/binary sources.
  - [x] Bound arbitrary input to 512 bytes.
  - [x] Compare `ParseSource` and `lexer.New(source).All()` followed by `New(tokens).Parse()`.
  - [x] Require lexical errors to remain `*lexer.LexError` and structural errors to remain `*SyntaxError`.
  - [x] Require nil program on failures and structurally identical ASTs on success.
  - [x] Check successful AST node-kind/token-kind consistency and bounded depth.
  - [x] Keep target in `parser/parser_test.go`; no extra test file.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual gofmt, focused/full tests, fuzz, and coverage status without claiming unexecuted checks.
- CI policy: CI/runner failures do not block subsequent independent increments.

- Implementation: `parser/parser_test.go`, `FuzzParseSourcePublicAPIParity`.
- The target caps inputs at 512 bytes; compares public API results/errors with the explicit lexer/parser pipeline; validates AST shape and depth.
- Test commit: `c2fc444bb73ca28bf5c7f71e4aa7a027a6cc3ced`.
- Local gofmt, focused/full Go tests, active fuzzing, and coverage have not been executed; no pass is claimed.

- GitHub Actions: Go CI (run 2464) and Runner Diagnostic (run 2078) both concluded failure for test commit `c2fc444bb73ca28bf5c7f71e4aa7a027a6cc3ced`. Both job-log downloads returned 404; the cause is unconfirmed and no CI pass is claimed.
