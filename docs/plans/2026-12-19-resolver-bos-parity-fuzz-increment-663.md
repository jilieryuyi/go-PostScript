# Increment 663 — Resolver-aware BOS end-to-end parity fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Scope: exercise arbitrary mixtures of BOS Type 3 and Type 6 system-name records through `ParseSourceWithSystemNameResolver`, and compare against the explicit resolver-aware Lexer → Parser pipeline.
- Test placement: extend `parser/parser_test.go`; do not add another test file.
- Production changes: only if a reproducible public API or resolver integration defect is exposed.
- Acceptance criteria:
  - [x] Generate bounded valid BOS streams from fuzz bytes, mixing Type 3 and Type 6 records, execution attributes, and unsigned indices.
  - [x] Bound generated streams to at most 24 records.
  - [x] Use deterministic resolvers with both successful and unresolved indices.
  - [x] Compare resolver call order/indices, lexical error type and details, parser error behavior, and successful AST equality between public API and explicit pipeline.
  - [x] Validate resolved token kinds, values, and execution flags for Type 3/Type 6 nodes.
  - [x] Keep the fuzz target in `parser/parser_test.go`; no extra test file.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual gofmt, focused/full tests, fuzz, and coverage status without claiming unexecuted checks.
- CI policy: CI/runner failures do not block subsequent independent increments.

- Implementation: `parser/parser_test.go`, `FuzzParseSourceWithSystemNameResolverParity`.
- The target generates at most 24 BOS records, mixes Type 3/Type 6 names and execution attributes, and deterministically resolves most indices while rejecting indices where `index % 11 == 10`.
- It compares resolver invocation order, error values, public API/pipeline AST equality, and resolved AST token/execution semantics.
- Test commit: `595d07a1329ba63665a152be8ad2b980c16796fc`.
- Local gofmt, focused/full Go tests, active fuzzing, and coverage have not been executed; no pass is claimed.

- Follow-up assertion commit: `ab3543a1ae8be6307781febcbeea546284878d1d`; it additionally checks exact resolver invocation prefixes on failure and all requested indices on success, and skips sub-record inputs too short to form a BOS record.
- GitHub Actions: Go CI (run 2466) and Runner Diagnostic (run 2080) failed for the follow-up commit; job metadata had `steps=null`, and logs were unavailable. Cause unconfirmed; no CI pass is claimed.
- Local clone/test attempt was blocked because the environment could not resolve `github.com`; gofmt, focused/full tests, active fuzzing, and coverage remain unexecuted.
