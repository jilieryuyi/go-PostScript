# Increment 1006 — Parser preflight mixed synthetic/positioned stream continuity

Date: 2026-12-20
Branch: `main`
Base: `945f1fe30f695ef6f38f5d6b697ef5ca3c0cfee8`

## Goal

Strengthen direct contract coverage for `validateTokenStreamSourceOrder` when synthetic tokens are interleaved with source-positioned tokens. The preflight validator should ignore absent source metadata without discarding the last known positioned span.

## Scope

- Keep all cases in the existing `parser/parser_test.go`.
- Add table-driven acceptance and rejection cases for positioned → synthetic → positioned token sequences.
- Assert that an intervening synthetic token does not reset the previous positioned end used for overlap/order validation.
- No production-code change unless a reproducible defect is exposed.
- Recheck pending/queued CI runs; do not treat absent jobs or artifacts as test evidence.

## Checklist

- [x] Inspect current `main`, preflight implementation, existing cases, and latest CI state.
- [x] Archive this incremental plan before implementation.
- [x] Add two focused interleaved synthetic/positioned stream cases to the existing Parser test table in test commit `b7be6e77c560c89470c6861aaa4588e4f287b8b5`.
- [x] Review expectations: the ordered sequence is accepted; an overlapping positioned span after an unpositioned synthetic token still reports the second positioned token's start position.
- [x] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` with exact commits and actual CI state.
- [x] Inspect Go CI #3063 (`50509516544`, pending with no jobs) and Runner Diagnostic #2677 (`50509516418`, queued with one queued job but no logs/steps/artifacts); no runner evidence is available.

## Guardrails

- No new Parser test file.
- Do not change production behavior without a demonstrated defect and a corresponding regression test.
- Pending/queued workflows are neither passes nor code failures.
- Test execution and coverage remain unverified until runner evidence is available.