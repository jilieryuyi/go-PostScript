# Increment 1496 — Radix integer ParseSource composite-context matrix

## Goal
Extend radix-integer integration validation from standalone atoms to all supported PostScript composite contexts, reusing the exhaustive Lexer grammar already present.

## Audit
- Lexer has exhaustive radix digit/base coverage and ParseSource already tests every legal radix digit value as a standalone atom.
- Parser has a broad decimal/exponent composite-context matrix, but the full radix base/digit matrix is currently standalone; the end-to-end gap is ensuring the same integer token values and source spans survive parsing inside arrays, procedures, and dictionary values.
- Keep all tests in `parser/parser_test.go`; do not duplicate Lexer-specific malformed radix classification tests.

## Planned work
- [x] Archive this plan before implementation.
- [x] Built a deterministic matrix for bases 2–36, every legal digit value, lowercase spellings, uppercase A–Z spellings where applicable, and a multi-digit value per base (1,150 distinct numeric spellings).
- [x] Parsed the matrix in array, procedure, and dictionary value contexts (three ParseSource calls, 3,450 integer operands).
- [x] Asserted each node is a non-executable Integer atom with the expected int64 value, exact raw spelling, and byte/line/column source span.
- [x] Verified dictionary key/value pair ordering and preserved all operands without truncation or reordering.
- [ ] Keep tests in the existing parser module test file; no new test file and no production change unless a reproducible defect is found.
- [ ] Run hosted CI and require gofmt, full tests, both 100% statement coverage gates, Race, all three Fuzz targets, and Vet.
- [ ] Mark the increment complete only after every CI step succeeds.

## Acceptance criteria
Every legal radix digit value for bases 2–36, in lower and uppercase forms where meaningful, plus multi-digit values, produces the same int64 value through ParseSource in array, procedure, and dictionary value contexts. Exact source spelling and spans remain intact. CI passes completely.

## Constraints
- Branch: `main` only.
- Tests grouped in `parser/parser_test.go`.
- No duplicate lexer tests or unnecessary new test files.
- No completion claim before final CI success.
