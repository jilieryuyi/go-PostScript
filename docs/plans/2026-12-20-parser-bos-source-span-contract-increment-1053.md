# Increment 1053 — BOS declared-size/source-span contract

Date: 2026-12-20
Branch: `main`
Base: `6e397af1a5f2817e77c517b54c13b7da2952b840`

## Goal

Make the Binary Object Sequence declared-size/source-span validation contract explicit, including exact matches, mismatches, reversed/negative offsets, and legacy unspecified positions.

## Checklist

- [x] Archive this plan before implementation.
- [ ] Add one table-driven test beside the existing BOS metadata tests in `parser/parser_test.go`.
- [ ] Verify exact declared-size/source-span match is accepted.
- [ ] Verify short and long spans are rejected with the source-span diagnostic.
- [ ] Verify negative start and reversed offsets are rejected.
- [ ] Verify all-zero source positions remain accepted for legacy/synthetic tokens.
- [ ] Recheck Go CI #3148 and Runner Diagnostic #2762; capture actual jobs/logs if available.
- [ ] Update plan, development plan, status, and log with exact evidence.

## Guardrails

- No production changes unless a test reveals a defect.
- Keep Parser tests consolidated in `parser/parser_test.go`.
- Do not claim tests or coverage passed without fresh executable CI evidence.
