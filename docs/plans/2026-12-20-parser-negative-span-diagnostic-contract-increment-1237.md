# Increment 1237 — Align negative source-span diagnostic tests with preflight contract

Date: 2026-12-20
Branch: `main`

## Evidence
The parser preflight implementation intentionally normalizes negative source offsets to zero for public diagnostic positions while preserving the invalid values in the error message. The existing tests are inconsistent:
- `TestParserValidationHelperContracts` expects the detailed `validateTokenSourceSpan` message in some cases but only the generic prefix in EOF and negative-span cases.
- `TestParseSourceMetadataErrorsPrecedeAtomPayloadErrors` still expects the original negative offset (-1), although the preflight path normalizes it to zero.
This creates stale assertions, not a reason to weaken preflight validation.

## Tasks
- [ ] Make all token-stream-preflight negative-span assertions expect the detailed source-span message.
- [x] Expect normalized diagnostic offset zero in the EOF/negative-span preflight cases.
- [ ] Keep direct composite parser error-position tests unchanged; they exercise a different non-preflight path.
- [x] Keep all tests in existing `parser/parser_test.go`.
- [ ] Validate Parser tests, exact 100.0% coverage, full tests, race, fuzz, and vet.

## Status
Test expectation correction committed as `59a11388731b01600ca08e9c42ed24b015c3e80c`. Runtime validation pending.
