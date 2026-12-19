# CRLF continuation coordinate validation across opaque BOS payloads — Increment 954

## Evidence

CI #2509 (commit `df6fad2`) shows `FuzzParseSourceBOSOpaquePayloadLineEndingPositions` rejects otherwise valid opaque BOS payloads ending in CR when the following source byte is LF:
- Lexer correctly records the byte offset after the CR and advances the line/column once.
- The following LF is consumed as the second half of CRLF without advancing line or column.
- Therefore the next token can begin one byte later at the same line/column as the previous token end.
- Parser's `validateOffsetCoordinateDelta` currently requires same-line byte delta to equal column delta exactly and rejects this valid CRLF continuation.

## Scope

- Permit the one-byte CRLF continuation gap (byte offset delta = column delta + 1) for same-line source coordinate transitions.
- Keep all other offset/line/column monotonicity checks strict.
- Add a focused regression assertion to the existing Parser source-position test group if a suitable helper is already present; do not add a new test file.
- No Lexer byte-consumption behavior changes.

## Checklist

- [x] Inspect CI #2509 diagnostics and trace the CRLF split-boundary behavior through Lexer opaque advancement and Parser coordinate validation.
- [x] Archive plan before implementation.
- [x] Updated `validateOffsetCoordinateDelta` to accept the one-byte CRLF continuation gap (offset delta = column delta + 1), while retaining the strict check for other mismatches.
- [x] Added a focused `CRLF continuation across token boundary` subtest to the existing Parser source-coordinate test group.
- [x] Updated development plan/status/log; CI is triggered by the production and regression-test commits.

## Acceptance

Valid CRLF split across a BOS payload boundary is accepted while arbitrary backwards spans and larger unexplained same-line offset gaps remain rejected.
