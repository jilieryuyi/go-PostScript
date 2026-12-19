# Increment 1014 — Mixed complete and unspecified source coordinates

Date: 2026-12-20
Branch: `main`
Base: `cce6b2f716d92fcbe037a62b66bd28b892fae82a`

## Goal
Specify Parser behavior when externally supplied tokens mix complete line/column metadata with intentionally unspecified (0,0) coordinate pairs, while retaining byte-offset ordering guarantees.

## Scope
- Add one table-driven regression to existing `parser/parser_test.go`.
- Positive cases: an offset-only token between fully positioned tokens; a fully positioned token following an offset-only token; EOF with offset-only metadata after a fully positioned token. Ensure byte offsets remain monotonic and parsing succeeds.
- Negative cases: partially specified coordinates (line zero/column nonzero or line nonzero/column zero) are rejected at the exact offending position.
- Verify AST token order and exact positions for accepted streams.
- No production change unless a reproducible contract violation is found.

## Checklist
- [x] Inspect Parser coordinate validation and existing synthetic-token rules.
- [x] Archive plan before implementation.
- [x] Add grouped mixed-coordinate acceptance/rejection cases in `parser/parser_test.go`: accept offset-only token metadata between complete positions and offset-only EOF metadata while retaining byte-offset order; reject line-only/column-only partial coordinate pairs at the offending position.
- [x] No production correction: existing validator treats (0,0) line/column as unspecified, keeps offset monotonicity active, and rejects half-specified pairs.
- [ ] Run gofmt, focused/full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [x] Inspect CI: no workflow run returned for test commit `0da30575abc7c8cde4fb18927396e7e6ced9117d`; Go CI #3069 (`50510647193`) remains pending with zero jobs; Runner Diagnostic #2683 (`50510647179`) remains queued without logs/steps.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` with exact commits and outcomes.

## Guardrails
- Keep Parser tests grouped in `parser/parser_test.go`.
- Treat (Line=0, Column=0) as unspecified coordinates, not as a positioned coordinate pair.
- Keep byte-offset ordering active even when line/column metadata is unspecified.
- Reject half-specified line/column pairs.
- No runtime validation claim without actual execution output.
