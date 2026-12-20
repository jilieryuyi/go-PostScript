# Increment 1432 — Mixed ASCII/BOS endianness matrix

Date: 2026-12-20
Branch: `main`

## Goal
Exercise all four standard Binary Object Sequence token variants (128–131) through the public `ParseSource` API when ASCII objects precede and follow the opaque binary sequence. Existing tests validate the four formats independently; the mixed-source integration case currently uses only token type 128.

## Planned work
- [x] 1432.1 Verify CI #3614 passed the full suite, 100% Lexer/Parser statement coverage, Race, all Fuzz targets and Vet for Increment 1431.
- [x] 1432.2 Inspect existing BOS fixture helpers and confirm `bosParserSource` / `bosParserObject` can generate all four byte-order variants without duplicating fixture logic.
- [x] 1432.3 Extend the existing `TestParseSourceMixedASCIIAndBinaryPrograms` in `parser/parser_test.go`; do not create a new test file or redundant helper.
- [ ] 1432.4 Convert the single type-128 mixed BOS case into a table covering 128, 129, 130 and 131.
- [ ] 1432.5 For every variant, assert ASCII/BOS/ASCII ordering, decoded nested integer, and non-overlapping source spans.
- [ ] 1432.6 Run gofmt, full tests, retain 100% Lexer/Parser statement coverage.
- [ ] 1432.7 Verify hosted CI including Race, all Fuzz targets and Vet; repair evidence-backed failures.
- [ ] 1432.8 Update syntax matrix and development records with exact evidence; close only after hosted CI succeeds.

## Constraints
- Directly on `main`.
- Keep tests grouped in `parser/parser_test.go`.
- Use the existing endian-aware helpers; avoid hand-encoding duplicate BOS headers.
- Do not infer complete BOS conformance from this four-case integration matrix.

## Acceptance
- All four BOS token variants pass through the same mixed ASCII public API path.
- Every case preserves object ordering, integer value and source-span boundaries.
- Full hosted CI passes for the source revision.
