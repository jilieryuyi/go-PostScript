# Increment 1390 — Preserve BOS header width in decoded metadata

Date: 2026-12-20
Branch: `main`
Scope: retain the actual BOS header width selected from source bytes, and validate it accurately in Parser.

## Findings
- The Lexer selects the extended header when the first one-byte count is zero. The decoded 16-bit count can still be 1..255.
- `BinaryObjectSequenceData` did not retain the selected header width.
- Parser inferred header width solely from `TopLevelCount > 255`, which misclassified valid small-count extended headers and could accept impossible envelope metadata.

## Incremental checklist
- [x] 1390.1 Confirm Lexer header selection and locate the metadata loss at the Lexer-to-Parser boundary.
- [x] 1390.2 Add `HeaderSize` to decoded BOS metadata; the Lexer records the actual 4- or 8-byte header selected from source bytes, while zero remains the legacy/manual-fixture sentinel.
- [x] 1390.3 Validate explicit header sizes, enforce the 4-byte count maximum of 255 and 8-byte count maximum of 65535, and calculate declared-size capacity using the preserved header width.
- [x] 1390.4 Extend `lexer/lexer_test.go` and `parser/parser_test.go` in place, including small-count extended-header metadata and malformed envelope boundaries; no new test files.
- [ ] 1390.5 Run targeted and full tests where execution is available; inspect CI for final source SHA `5fb428f0372db5bc216d62552df40459a3207a5a`. CI #3561 (`50600691507`) is queued; no test result yet.

## Compatibility policy
- Lexer-produced BOS values always carry the actual 4- or 8-byte header width.
- A zero header-width field remains accepted for existing callers that manually construct `BinaryObjectSequenceData`; Parser retains the previous count-based inference only for this legacy zero value.
- An explicit normal header cannot represent more than 255 top-level objects. An explicit extended header may represent counts 1..65535.

## Guardrails
- Main branch only.
- Keep all Lexer BOS tests in `lexer/lexer_test.go` and Parser BOS tests in `parser/parser_test.go`.
- Do not report tests passing until a real test run completes.

## Implementation notes
- Added `BinaryObjectSequenceData.HeaderSize`; `decodeBinaryObjectSequence` fills it from the header form selected by `scanBinaryObjectSequence`.
- Parser uses explicit metadata when present and retains count-based inference only for zero-value legacy fixtures.
- Added tests for explicit 8-byte/small-count acceptance, insufficient 8-byte envelope capacity, invalid header widths, and 4-byte/count overflow.

## Additional boundary audit
- Parser now rejects explicit 8-byte metadata with `TopLevelCount > 65535`, matching the 16-bit extended-header field width.
- Added table-driven coverage for the exact 65535 limit and 65536 overflow in the existing `parser/parser_test.go`.
- CI #3560 was cancelled by subsequent source updates before execution. The current candidate is CI #3561 for the latest source SHA.
