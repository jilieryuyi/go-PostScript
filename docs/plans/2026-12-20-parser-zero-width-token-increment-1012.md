# Increment 1012 — Zero-width positioned token boundaries

Date: 2026-12-20
Branch: `main`
Base: `3ced083b16bf805712a9dbf0f36f2cccfeaf5e3d`

## Goal
Exercise positioned zero-width non-EOF tokens as first-class source spans. Confirm repeated zero-width markers at a shared boundary preserve AST metadata and allow the next token to begin at that exact boundary, while backward coordinates at an equal byte offset remain invalid.

## Scope
- Add one grouped regression in existing `parser/parser_test.go`.
- Positive case: positioned integer, repeated zero-width Mark tokens at the same complete coordinate, following integer beginning at that coordinate, then EOF.
- Assert Parser acceptance, AST order, exact zero-width spans, and following token/EOF spans.
- Negative case: a zero-width positioned marker advances line/column at the same byte offset, then a later token returns to an earlier coordinate; assert coordinate-order rejection.
- No new test file; production change only if a concrete defect appears.

## Checklist
- [x] Inspect token source-order validation and atom payload semantics for Mark tokens.
- [x] Archive plan before implementation.
- [x] Add positive and negative zero-width positioned token regressions in `parser/parser_test.go`: repeated Mark tokens at one boundary preserve zero-width spans in the AST; a later token returning to an earlier line/column at the same byte offset is rejected.
- [x] No production correction: code inspection shows zero-width positioned tokens participate in monotonic offset/coordinate validation and preserve the previous end position; both valid and invalid paths are covered.
- [ ] Run gofmt, focused/full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [x] Inspect CI: no workflow run returned for test commit `5d674d9a27979c8c6a8aab295df51c10d82acbe8`; Go CI #3069 (`50510647193`) remains pending with zero jobs; Runner Diagnostic #2683 (`50510647179`) remains queued without logs/steps.
- [x] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` with exact commits and outcomes.

## Guardrails
- Keep Parser tests grouped in `parser/parser_test.go`.
- Do not confuse a positioned zero-width span with a source-less synthetic token (all-zero Position).
- Preserve nondecreasing offsets and coordinates across adjacent positioned tokens.
- No runtime validation claim without actual execution output.
