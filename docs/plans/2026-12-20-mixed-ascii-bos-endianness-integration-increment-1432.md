# Increment 1432 — Mixed ASCII/BOS endianness matrix

Date: 2026-12-20
Branch: `main`

## Goal
Exercise all four standard Binary Object Sequence token variants (128–131) through the public `ParseSource` API when ASCII objects precede and follow the opaque binary sequence. Existing tests validate the four formats independently; the mixed-source integration case currently uses only token type 128.

## Planned work
- [x] 1432.1 Verify CI #3614 passed the full suite, 100% Lexer/Parser statement coverage, Race, all Fuzz targets and Vet for Increment 1431.
- [x] 1432.2 Inspect existing BOS fixture helpers and confirm `bosParserSource` / `bosParserObject` can generate all four byte-order variants without duplicating fixture logic.
- [x] 1432.3 Extend the existing `TestParseSourceMixedASCIIAndBinaryPrograms` in `parser/parser_test.go`; do not create a new test file or redundant helper.
- [x] 1432.4 Converted the mixed BOS case into a table covering token types 128, 129, 130 and 131.
- [x] 1432.5 Every variant asserts ASCII/BOS/ASCII ordering, decoded nested integer, and non-overlapping source spans.
- [x] CI #3615 passed gofmt, full tests, and retained 100% Lexer/Parser statement coverage.
- [x] CI #3615 passed Race, all three configured Fuzz targets, and Vet; no regressions found.
- [x] Updated syntax matrix and development plan/status/log with CI #3615 evidence; increment closed.

## Constraints
- Directly on `main`.
- Keep tests grouped in `parser/parser_test.go`.
- Use the existing endian-aware helpers; avoid hand-encoding duplicate BOS headers.
- Do not infer complete BOS conformance from this four-case integration matrix.

## Acceptance
- All four BOS token variants pass through the same mixed ASCII public API path.
- Every case preserves object ordering, integer value and source-span boundaries.
- Full hosted CI passes for the source revision.
