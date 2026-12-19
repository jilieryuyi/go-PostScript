# Increment 1011 — Mixed synthetic and positioned token AST preservation

Date: 2026-12-20
Branch: `main`
Base: `59ae0f25659b83dff61eac9af9d0125b56ef049f`

## Goal
Verify that multiple source-less synthetic tokens interleaved between positioned lexer-like tokens survive complete Parser traversal without changing token order, values, or source metadata, and that the next positioned token is still validated against the last positioned end rather than a synthetic zero position.

## Scope
- Add one grouped regression to existing `parser/parser_test.go`.
- Build a token stream with a positioned integer, multiple synthetic integer/name tokens, a following positioned integer, and a zero-width EOF.
- Assert Parse succeeds, all AST nodes preserve order/kind/value and exact Start/End metadata, synthetic nodes retain zero positions, and the EOF boundary is accepted.
- Add a companion malformed overlap case after synthetic tokens to prove synthetic spans do not reset the previous positioned end.
- No new test file; no production change unless a concrete defect appears.

## Checklist
- [x] Inspect existing token-stream preflight rules and current synthetic-token acceptance cases.
- [x] Archive plan before implementation.
- [ ] Add complete Parse/AST preservation and post-synthetic overlap regression in `parser/parser_test.go`.
- [ ] Correct production code only if the new regression exposes a reproducible bug.
- [ ] Run gofmt, focused/full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [ ] Inspect current Go CI and Runner Diagnostic jobs/logs.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` with exact commits and results.

## Guardrails
- Keep Parser tests in `parser/parser_test.go`.
- Preserve synthetic all-zero positions; do not fabricate coordinates.
- Preserve monotonic ordering across positioned tokens even when synthetic tokens intervene.
- No runtime validation claim without actual execution output.
