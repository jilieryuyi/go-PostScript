# Increment 1008 — Parser EOF validation precedence

Date: 2026-12-20
Branch: `main`
Base: `7acaabf8e0cefe08ce85542e0eb696efc0347b1a`

## Goal

Make EOF validation follow the same deterministic source-metadata-first ordering as other tokens. The current preflight checks EOF width and structural payload before entering the shared token loop, so an EOF with multiple malformed fields can report a payload/width error before a more fundamental invalid source span or coordinate error.

## Scope

- Keep all regression cases in the existing `parser/parser_test.go`.
- Add precedence cases for EOF combining malformed payload with negative offset, partial coordinates, and malformed width.
- Move EOF width validation into the shared loop after token kind, source span, and coordinate checks, before structural payload validation.
- Remove the duplicate early EOF structural payload check; the shared loop already validates structural payloads.
- Preserve early EOF presence/trailing-token checks.
- No new test file.

## Checklist

- [x] Inspect current main implementation and existing EOF validation cases.
- [x] Archive this plan before implementation.
- [x] Add three table-driven precedence regressions to `parser/parser_test.go` in commit `8fa8302c692a67c57ced26eeb73d877e02a98e56`.
- [x] Move EOF width validation into the shared validation loop after source-span and coordinate checks; remove duplicate early payload validation. Commit `4525cc18d6ca86ccc861e979c5f0a67866921de3`.
- [ ] Run gofmt, focused Parser tests, full tests, race, fuzz, Vet, and coverage; execution is not available through the GitHub file/Actions connection. Await CI; no pass is claimed.
- [x] Inspect fresh Go CI #3066 (`50510100765`): pending with zero jobs at inspection; no logs or test output available.
- [x] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` with exact commits and outcomes.

## Guardrails

- No new Parser test file.
- Keep error messages stable.
- Do not claim runtime validation without actual execution output.
