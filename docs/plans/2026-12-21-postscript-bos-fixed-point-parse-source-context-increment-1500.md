# Increment 1500 — BOS fixed-point ParseSource composite-context matrix

## Goal
Exercise BOS Type 2 fixed-point real records through the public ParseSource API, closing the integration gap between existing record-decoding/Parser tests and end-to-end ASCII composite contexts.

## Audit
- Existing Parser tests exercise Type 2 fixed-point signed 32-bit extrema for scales 1 through 31, but construct pre-tokenized input and therefore do not validate the public ParseSource path.
- Existing ParseSource tests cover BOS IEEE-754 real records (Type 2 with zero scale) and endian/native-endian variants; those are distinct from nonzero-scale fixed-point records.
- Reuse the existing BOS fixture helpers and keep additions in `parser/parser_test.go`.
- Focus on representative scale boundaries (1 and 31), signed mantissa extrema, all four BOS stream variants (128–131), and the same four contexts used by recent primitive integration increments.

## Planned work
- [x] Archive this detailed plan before implementation.
- [ ] Build Type 2 fixed-point records with nonzero scales 1 and 31 and signed int32 boundary mantissas.
- [ ] Exercise token types 128, 129, 130, and 131 through public ParseSource.
- [ ] Cover top-level BOS, ASCII array, procedure, and dictionary-value contexts.
- [ ] Assert Real atom kind/value, literal execution attribute, BOS child order, and exact source byte spans.
- [ ] Keep tests consolidated in `parser/parser_test.go`; do not add a new test file.
- [ ] Run hosted CI on the final source SHA; require gofmt, full tests, both 100% statement-coverage gates, Race, all three Fuzz targets, and Vet.

## Acceptance criteria
For both selected fixed-point scales, signed int32 boundary mantissas decode to the expected real values through ParseSource for every BOS byte-order/native-real token type and each selected context. All AST metadata and source spans are correct, and the complete CI workflow succeeds.

## Constraints
- Branch: `main` only.
- No production changes unless a reproducible defect is found.
- No new test files.
- Preserve exact byte offsets; binary payload bytes may contain line breaks and affect line coordinates.

## Dependency / baseline
- Increment 1499 source SHA `94dc97a6d923baaba8c42874d8e44ffe63f3cb49` passed CI #3761 (run `50666861311`), including all workflow steps.
