# Increment 1262 — BOS envelope metadata boundary coverage

Date: 2026-12-20
Branch: `main`
Status: test implementation committed; CI validation pending.

## Objective
Extend direct unit coverage for `validateBinarySequenceMetadata` at the upper token-type boundary and the extended-header-size threshold.

## Evidence
- The helper accepts optional token types 128–131 and rejects values outside that inclusive interval.
- For declared total sizes, it selects a 4-byte header when `TopLevelCount <= 255` and an 8-byte header when `TopLevelCount > 255`.
- Existing Parser integration tests exercise unsupported token type 127 and 4-byte-header record-size validation. The reviewed test set does not clearly exercise token type 132 or the extended 8-byte-header branch directly.
- Tests belong in the existing `parser/parser_test.go`; no new file is needed.

## Scope
- Add table-driven direct tests for token type 132 rejection and valid/undersized total sizes when `TopLevelCount > 255`.
- Assert exact errors for invalid metadata and nil error for the valid 8-byte header boundary.
- Include source span metadata only where needed to verify the optional span check is not accidentally conflated with header sizing.
- No production behavior change.

## Validation
- CI #3393 (run ID `50564435420`) is still queued at plan creation, with its sole test job queued and no steps.
- Do not claim gofmt, tests, 100% coverage, race, fuzz, or vet until a completed run reports those results.

## Checklist
- [x] Archive plan before implementation.
- [x] Added `TestValidateBinarySequenceMetadataExtendedHeaderBoundaries` to existing `parser/parser_test.go`.
- [x] Verified token type 132 rejection and 8-byte header boundaries for empty and one-record payloads.
- [x] Updated plan, status, and development logs.
- [ ] Inspect CI and repair actionable failures.

## Completion
Test implementation committed in `f302b9712d9eef11cc63e65024674db38563b045`. CI validation pending.
