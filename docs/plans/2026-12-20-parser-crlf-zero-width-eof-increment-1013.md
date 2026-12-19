# Increment 1013 — CRLF transitions around zero-width tokens and EOF

Date: 2026-12-20
Branch: `main`
Base: `6bf667f6bc841d48d1c3e18448c7444163256a26`

## Goal
Cover the interaction between a CRLF byte/coordinate transition, positioned zero-width tokens, and a zero-width EOF at the final boundary.

## Scope
- Add one grouped regression to existing `parser/parser_test.go`.
- Build a token stream whose preceding token ends immediately before the LF byte (after CR), followed by a zero-width token at the post-CRLF coordinate, another zero-width token at the same coordinate, and EOF at that same final boundary.
- Assert successful Parse, AST node order, and exact spans; EOF remains excluded from AST.
- Add a negative companion case with EOF moved backward relative to the final positioned zero-width token; assert source-order rejection.
- No production change unless a reproducible defect is found.

## Checklist
- [x] Inspect existing CRLF boundary allowance and zero-width token validation.
- [x] Archive plan before implementation.
- [x] Add grouped positive and negative CRLF/zero-width/EOF boundary cases in `parser/parser_test.go`: a token ending before LF, repeated zero-width tokens and EOF at the post-CRLF coordinate; reject EOF moved backward behind the final positioned token.
- [x] No production correction: inspected validation flow; CRLF line transition and equal-coordinate zero-width spans are accepted, while a backward EOF offset is rejected by the existing monotonic offset check.
- [ ] Run gofmt, focused/full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [x] Inspect CI: no workflow run returned for test commit `cd7d0296b47c1f352668a78716ff7cffcd3cdb95`; Go CI #3069 (`50510647193`) remains pending with zero jobs; Runner Diagnostic #2683 (`50510647179`) remains queued without logs/steps.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` with exact commits and outcomes.

## Guardrails
- Keep Parser tests grouped in `parser/parser_test.go`.
- Preserve byte offsets and one-based line/column coordinates.
- Distinguish a zero-width positioned token from an all-zero synthetic token.
- No runtime validation claim without actual execution output.
