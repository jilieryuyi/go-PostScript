# Increment 663 — Resolver-aware BOS end-to-end parity fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned; implementation pending
- Module: `parser`
- Scope: exercise arbitrary mixtures of BOS Type 3 and Type 6 system-name records through `ParseSourceWithSystemNameResolver`, and compare against the explicit resolver-aware Lexer → Parser pipeline.
- Test placement: extend `parser/parser_test.go`; do not add another test file.
- Production changes: only if a reproducible public API or resolver integration defect is exposed.
- Acceptance criteria:
  - [ ] Generate bounded valid BOS streams from fuzz bytes, mixing Type 3 and Type 6 records, execution attributes, and unsigned indices.
  - [ ] Bound generated streams to at most 24 records.
  - [ ] Use deterministic resolvers with both successful and unresolved indices.
  - [ ] Compare resolver call order/indices, lexical error type and details, parser error behavior, and successful AST equality between public API and explicit pipeline.
  - [ ] Validate resolved token kinds, values, and execution flags for Type 3/Type 6 nodes.
  - [ ] Keep the fuzz target in `parser/parser_test.go`; no extra test file.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual gofmt, focused/full tests, fuzz, and coverage status without claiming unexecuted checks.
- CI policy: CI/runner failures do not block subsequent independent increments.
