# Increment 1071 — BOS character-data end-to-end fixture offsets

Date: 2026-12-20
Branch: `main`

## Goal

Repair the BOS character-data end-to-end test fixtures identified by the historical Go CI #3155 race log. Keep all related tests in the existing `parser/parser_test.go`; do not change production parsing code unless fixture inspection proves a runtime defect.

## Findings

- BOS header total-size fields include the header bytes, while object string/name offsets are relative to the BOS payload.
- Several fixtures used a payload-relative size as the total-size field, causing truncation.
- Several character-data offsets incorrectly included the four-byte BOS header.
- Little-endian BOS fixtures encoded the header total-size field in big-endian order.

## Incremental tasks

- [x] Inspect historical CI failures and current decoder/header semantics.
- [x] Archive this plan before changing implementation or tests.
- [ ] Add a shared test helper that emits a BOS header with the correct total size and byte order.
- [ ] Correct affected character-data offsets in shared, mixed-range, mixed-empty, and reverse/contained range tests.
- [ ] Migrate related end-to-end fixtures to the shared helper, preserving the existing module test file.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` with completion and verification state.
- [ ] Verify focused Parser tests and inspect the resulting GitHub Actions run; do not claim tests passed without evidence.

## Scope and constraints

- Tests only; no production-code changes expected.
- Keep all Parser tests in `parser/parser_test.go`.
- CI failures or runner queue delays must not block subsequent development, but verification remains explicitly pending until observed.
