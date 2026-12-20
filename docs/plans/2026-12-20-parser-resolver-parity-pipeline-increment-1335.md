# Increment 1335 — Parser resolver parity pipeline correction

Date: 2026-12-20
Target branch: `main`
Base: `4d1028d70b633c5eaf309dc0b7ad522612a8600e`

## Evidence

The #3491 Parser diagnostic artifact showed failures in `FuzzParseSourceWithSystemNameResolverParity`: public API results were compared against a pipeline that tokenized without a Lexer resolver (correct) but also constructed the Parser without the resolver (incorrect). The public API delegates the resolver to `NewWithSystemNameResolver`.

## Plan

- [x] Inspect public API implementation and the explicit parity fuzz pipeline.
- [x] Keep Lexer tokenization resolver-free, matching `ParseSourceWithSystemNameResolver`.
- [x] Pass the independently created `pipelineResolver` to `NewWithSystemNameResolver` so the explicit pipeline exercises the same parser-stage resolution.
- [ ] Run the focused fuzz seed and Parser test suite on this exact commit.
- [ ] Reconcile the remaining BOS fixture payload errors, zero-length alias assertion, binary source-position failures, and VM failures from current-source CI.
- [ ] Run full tests, race, fuzz, vet, and coverage before marking validation complete.

## Files

- `parser/parser_test.go`: one-line resolver parity pipeline correction.
- `docs/plans/2026-12-20-parser-resolver-parity-pipeline-increment-1335.md`: this incremental archive.
- `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, `DEVELOPMENT_LOG.md`: incremental status.
