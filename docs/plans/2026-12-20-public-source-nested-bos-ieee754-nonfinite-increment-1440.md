# Increment 1440 — Nested public-source BOS IEEE-754 non-finite rejection

Date: 2026-12-20
Branch: `main`

## Goal
Exercise the non-finite Type 2 BOS real rejection path inside nested PostScript composites through public `ParseSource(source)`, ensuring the diagnostic points to the embedded BOS token rather than the enclosing procedure/dictionary/array.

## Planned work
- [x] Verify Increment 1439 CI #3629 (run `50616202989`) passed all required validation gates on final source SHA `46ddd7a7d7c7b071a91dd8404a7004020ed9e05b`.
- [x] Inspect the existing non-finite BOS IEEE-754 test matrix and reuse its established four token variants and payload encoding.
- [x] Archive this dedicated plan before source changes.
- [x] Add a table-driven test in `parser/parser_test.go` embedding positive infinity, negative infinity, and quiet NaN in procedure → dictionary → array → BOS real-array context for token variants 128–131.
- [x] Assert the public parser rejects each case with the established non-finite BOS diagnostic and exact BOS source offset/line/column.
- [x] Keep parser tests grouped in the existing test file; no new test file and no production changes unless a reproducible defect is found.
- [x] Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet in hosted CI.
- [x] Record the CI gofmt failure and correction; close after green CI on final source revision.

## Constraints
- Work directly on `main`; no feature branches.
- Keep related tests in `parser/parser_test.go`.
- Save incremental plan, status, and log updates.
- Do not claim local test execution; use hosted CI evidence.
- CI failures do not block further work but must be diagnosed and corrected.

## Acceptance
- All 12 combinations (four BOS token variants × three non-finite patterns) are rejected through `ParseSource(source)`.
- Error type and message remain stable: `*SyntaxError` and `binary real object has non-finite payload`.
- Error position exactly matches the embedded BOS token start after the ASCII prefix.
- All hosted CI gates pass on the final source commit.


- [x] Added `TestParseSourceNestedBOSIEEE754NonFiniteRealsRejectAtEmbeddedSource` in `parser/parser_test.go`.
- [x] Covered four BOS variants × positive infinity, negative infinity, and quiet NaN.
- [x] Asserted embedded BOS token offset/line/column and matching `*SyntaxError` diagnostic through `ParseSource(source)`.
- Source test commit: `792f451b9910f76da730b8482588c4c6ec128362`; hosted CI validation pending.


## CI formatting correction
- CI #3630 (run `50616432761`, source SHA `792f451b9910f76da730b8482588c4c6ec128362`) flagged one extra blank line before the new test comment, matching the gofmt-only issue from Increment 1439.
- Removed the extra blank line in commit `b015cb924c340045ec30e1fe9948cecbab2474a7`; replacement CI pending.
\n\n## Validation closure\n- [x] CI #3631 (run `50616536198`, final source SHA `b015cb924c340045ec30e1fe9948cecbab2474a7`) passed gofmt, `go test ./...`, Lexer and Parser 100.0% statement coverage and coverage gate, Race, all three configured Fuzz targets, and Vet.\n- [x] Closed Increment 1440.\n