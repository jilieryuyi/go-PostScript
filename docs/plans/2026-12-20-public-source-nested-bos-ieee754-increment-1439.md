# Increment 1439 — Nested public-source BOS IEEE-754 integration

Date: 2026-12-20
Branch: `main`

## Goal
Verify that scale-zero BOS Type 2 IEEE-754 real arrays are correctly parsed when embedded inside ordinary nested PostScript composites, through the public `ParseSource(source)` entry point, for all four BOS token variants.

## Planned work
- [x] Verify Increment 1438 CI #3627 (run `50615717416`) passed gofmt, full tests, Lexer/Parser 100% statement coverage and gate, Race, all three Fuzz targets, and Vet.
- [x] Inspect existing nested-composite BOS integration and finite IEEE-754 byte-order tests; identify that they are covered separately but not combined in one public-source nested case.
- [x] Archive this plan before modifying source tests.
- [x] Add a grouped table-driven test to `parser/parser_test.go` for BOS token types 128, 129, 130, and 131 embedded inside procedure → dictionary → array → BOS array.
- [x] Assert the complete AST nesting, real token kind, exact float64 bit representation, signed-zero behavior, and BOS source start offset for each variant.
- [x] Keep tests in the existing parser test file; no new test file and no production changes unless a reproducible defect is exposed.
- [x] Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet in hosted CI.
- [x] Record CI formatting failure and correction; close after green CI run for final source revision.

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

- [x] Added `TestParseSourceNestedBOSIEEE754RealsAcrossByteOrders` to the existing `parser/parser_test.go`; no new test file.
- [x] Added nested procedure → dictionary → array → BOS real-array assertions for token variants 128–131.
- [x] Retained exact binary32-to-float64 bit comparisons for positive one, negative zero, and smallest positive subnormal, including sign-bit checks.
- [x] Asserted the BOS envelope starts at the exact source offset, line 3, column 1.
- Source test commit: `0e9d1a781dcddaf9c215aa5fe662aa6f236c6bfe`; hosted CI validation pending.


## CI failure analysis and correction
- CI #3628 (run `50616007155`, source SHA `0e9d1a781dcddaf9c215aa5fe662aa6f236c6bfe`) flagged only an extra blank line before the new test comment in `parser/parser_test.go`; its gofmt diff removed that empty line.
- Full tests and the parser/lexer coverage gates, Race, all three Fuzz targets, and Vet passed in the same run despite the formatting gate failure.
- Removed the extra blank line in commit `46ddd7a7d7c7b071a91dd8404a7004020ed9e05b`; replacement CI #3629 (run `50616202989`) passed all checks on final source SHA `46ddd7a7d7c7b071a91dd8404a7004020ed9e05b`; Increment 1439 closed.
\n\n## Validation closure\n- [x] CI #3629 (run `50616202989`, final source SHA `46ddd7a7d7c7b071a91dd8404a7004020ed9e05b`) passed gofmt, `go test ./...`, Lexer and Parser 100.0% statement coverage and coverage gate, Race, all three configured Fuzz targets, and Vet.\n- [x] Closed Increment 1439.\n