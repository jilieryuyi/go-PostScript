# Increment 1082 — Source metadata versus payload diagnostic precedence

Date: 2026-12-20
Branch: `main`

## Goal
Lock down deterministic preflight diagnostics when a token has both invalid source metadata and an invalid payload. Source span and coordinate validation must win before structural/atom payload validation.

## Findings
- `validateTokenStreamSourceOrder` checks token kind, source span, start/end coordinates, EOF width, then structural/atom/array payloads.
- Existing tests validate malformed source metadata and malformed payloads separately; EOF-specific combinations exist, but ordinary atom tokens do not have a focused conflicting-fault precedence case.
- Whole-stream preflight should reject before any earlier EncodedName resolver callback.

## Tasks
- [x] Inspect source metadata validation order and existing conflicting-fault coverage.
- [x] Archive this plan before test edits.
- [x] Add table-driven atom-token cases combining invalid coordinates or source span with malformed integer payload.
- [x] Assert exact metadata error and position wins, zero resolver calls, unchanged parser state, and cached error stability.
- [x] Keep tests in existing `parser/parser_test.go`; no new test file.
- [x] Update development plan/status/log and inspect Actions.
- [x] Report tests as unverified: Go CI is pending without jobs and diagnostic validation is queued without logs.

## Acceptance criteria
For a token with both malformed source metadata and malformed atom payload, metadata validation wins deterministically and preflight causes no resolver side effects or parser-state mutation.


## Implementation
- Test commit: `70049644cac6329bef6534d409997285ce6a922e`.
- Added `TestParseSourceMetadataErrorsPrecedeAtomPayloadErrors` with negative source span, partial start coordinates, and partial end coordinates paired with an invalid integer payload.
- Asserted exact metadata diagnostic/location, resolver suppression, state rollback, and cached error stability.
- No production change; current preflight order already implements the intended contract.


## CI observation
- Go CI run 50526068029: pending; no jobs reported.
- Runner Diagnostic run 50526067977: validation job 155901873750 is queued; no logs available.
- Go CI: https://github.com/jilieryuyi/go-PostScript/actions/runs/50526068029
- Runner Diagnostic: https://github.com/jilieryuyi/go-PostScript/actions/runs/50526067977
