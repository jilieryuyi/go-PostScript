# Increment 1396 — BOS character payload byte semantics

Date: 2026-12-20
Branch: `main`
Scope: verify that BOS Name/String offsets and lengths are interpreted as byte ranges, not Unicode code-point counts, and that arbitrary PostScript character bytes survive Go string materialization unchanged.

## Audit
- Decoder slices `payload[offset:offset+length]` and converts the selected bytes directly to Go strings; range validation is byte-based.
- Existing tests cover shared, identical, contained, reverse, overlapping and exact-end character ranges, unaligned offsets, and malformed range boundaries across encodings.
- Existing UTF-8 position tests concern source positions, not BOS payload byte preservation. No focused BOS test was found for a non-UTF-8 Name payload adjacent to a multibyte UTF-8 String payload.
- Add a compact four-encoding matrix to the existing lexer test file. This verifies exact bytes and byte lengths without introducing new test files or changing production behavior.

## Checklist
- [x] 1396.1 Audit Name/String offset and length decoding and confirm ranges are byte-based.
- [x] 1396.2 Cross-reference existing character-data overlap, sharing and exact-end tests.
- [x] 1396.3 Add regression coverage for invalid-UTF-8 Name bytes and multibyte UTF-8 String bytes across encodings 128–131 in existing `lexer/lexer_test.go`.
- [x] 1396.4 Assert exact byte-for-byte Name/String values and byte lengths for all four encodings.
- [ ] 1396.5 Run targeted/full tests, race, fuzz, vet, gofmt and Lexer/Parser 100% statement coverage.
- [x] 1396.6 Reconcile CI: run 50601485994 was cancelled by the source push; replacement run 50601722932 is queued (not a pass).
- [x] 1396.7 Update plan, development plan, status and log with evidence-backed results.

## Validation limitations
- CI run 50601485994 was cancelled by the source push. Replacement run 50601722932 is queued; no test result is available yet.
- Local Go execution has not been available in this session; no runtime validation is claimed until evidence is obtained.
- Keep regression tests consolidated in `lexer/lexer_test.go`.
