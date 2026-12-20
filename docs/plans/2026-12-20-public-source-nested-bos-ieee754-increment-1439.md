# Increment 1439 — Nested public-source BOS IEEE-754 integration

Date: 2026-12-20
Branch: `main`

## Goal
Verify that scale-zero BOS Type 2 IEEE-754 real arrays are correctly parsed when embedded inside ordinary nested PostScript composites, through the public `ParseSource(source)` entry point, for all four BOS token variants.

## Planned work
- [x] Verify Increment 1438 CI #3627 (run `50615717416`) passed gofmt, full tests, Lexer/Parser 100% statement coverage and gate, Race, all three Fuzz targets, and Vet.
- [x] Inspect existing nested-composite BOS integration and finite IEEE-754 byte-order tests; identify that they are covered separately but not combined in one public-source nested case.
- [x] Archive this plan before modifying source tests.
- [ ] Add a grouped table-driven test to `parser/parser_test.go` for BOS token types 128, 129, 130, and 131 embedded inside procedure → dictionary → array → BOS array.
- [ ] Assert the complete AST nesting, real token kind, exact float64 bit representation, signed-zero behavior, and BOS source start offset for each variant.
- [ ] Keep tests in the existing parser test file; no new test file and no production changes unless a reproducible defect is exposed.
- [ ] Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet in hosted CI.
- [ ] Record any CI failures and corrections; close this increment only after a green CI run for the final source revision.

## Constraints
- Work directly on `main`; do not create or switch branches.
- Group parser tests in `parser/parser_test.go`.
- Keep source and docs incrementally archived.
- Do not claim local test execution; hosted CI is the validation source.
- CI failures do not block continuing, but must be diagnosed and corrected before closure.

## Acceptance
- Each BOS token variant 128–131 parses in the same nested procedure/dictionary/array context.
- The AST retains all composite levels and the BOS real array as the innermost value.
- Real values match their binary32-derived float64 representation bit-for-bit, including negative zero.
- The BOS token starts at the exact source offset/line/column after the ASCII prefix.
- All required hosted CI gates pass on the final source commit.
