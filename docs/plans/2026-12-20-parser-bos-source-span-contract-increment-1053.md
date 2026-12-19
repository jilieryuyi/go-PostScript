# Increment 1053 — BOS declared-size/source-span contract

Date: 2026-12-20
Branch: `main`
Base: `6e397af1a5f2817e77c517b54c13b7da2952b840`

## Goal

Make the Binary Object Sequence declared-size/source-span validation contract explicit, including exact matches, mismatches, reversed/negative offsets, and legacy unspecified positions.

## Checklist

- [x] Archive this plan before implementation.
- [x] Added one table-driven test beside the existing BOS metadata tests in `parser/parser_test.go`.
- [x] Verify exact declared-size/source-span match is accepted.
- [x] Verify short and long spans are rejected with the source-span diagnostic.
- [x] Verify negative start and reversed offsets are rejected.
- [x] Verify all-zero source positions remain accepted for legacy/synthetic tokens.
- [x] Rechecked Go CI #3148 (no allocated jobs) and Runner Diagnostic #2762 (queued, no steps/logs).
- [x] Updated plan, development plan, status, and log with implementation and CI evidence.

## Guardrails

- No production changes unless a test reveals a defect.
- Keep Parser tests consolidated in `parser/parser_test.go`.
- Do not claim tests or coverage passed without fresh executable CI evidence.
