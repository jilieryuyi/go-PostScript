# Increment 1007 — Parser EOF source-metadata validation

Date: 2026-12-20
Branch: `main`
Base: `3b6c03c7b7b4d8c0069b6cb37c7bb03ddc1048dc`

## Goal

Close a focused gap in direct Parser preflight coverage for malformed EOF source metadata. EOF receives early structural checks, but it must still pass the same source-span and coordinate validation as every other token.

## Scope

- Keep all Parser cases in the existing `parser/parser_test.go`.
- Add a negative-offset, zero-width EOF case to prove the later source-span validator rejects it.
- Add an EOF with partial line/column metadata to prove coordinate validation is applied to EOF.
- Assert diagnostic type, message, and source position.
- No production change unless these regressions expose an actual defect.

## Checklist

- [x] Inspect current main, EOF preflight ordering, existing direct token-stream contract cases, and latest workflow state.
- [x] Archive this plan before implementation.
- [x] Add the two focused EOF metadata cases to `parser/parser_test.go` in commit `0e5497ee993056419f07cf112af989fcd415c38e`.
- [ ] Run gofmt, focused Parser tests, full tests, race, fuzz, Vet, and coverage; execution is unavailable through the current GitHub connection and no pass is claimed.
- [x] Inspect Go CI #3064 (`50509850652`, pending with zero jobs) and Runner Diagnostic #2678 (`50509850632`, queued with one queued job but no logs/steps); no test output or pass/fail evidence is available.
- [x] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` with exact commits and outcomes.

## Guardrails

- No new Parser test file.
- No production behavior changes without a demonstrated defect and regression.
- Do not mark runtime validation complete without actual test output.
