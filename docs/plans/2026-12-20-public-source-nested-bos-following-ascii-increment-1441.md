# Increment 1441 — Nested BOS payload continuation into following ASCII operands

Date: 2026-12-20
Branch: `main`

## Goal
Verify that after decoding a BOS IEEE-754 real array embedded in a nested PostScript array, parsing resumes at the exact byte immediately following the binary payload and retains the next ASCII operand in the correct AST order.

## Planned work
- [x] Verify Increment 1440 CI #3631 (run `50616536198`) passed all required gates on final source SHA `b015cb924c340045ec30e1fe9948cecbab2474a7`.
- [x] Inspect the existing nested finite BOS IEEE-754 integration test and identify that its enclosing array closes immediately after the BOS payload, so it does not verify a following ASCII sibling in that same nested array.
- [x] Archive this plan before source changes.
- [x] Extend the existing table-driven test in `parser/parser_test.go` with an ASCII integer immediately following the embedded BOS payload.
- [x] Assert the BOS array end offset, following integer value/kind, sibling ordering, and exact one-byte source span for the ASCII operand for variants 128–131.
- [x] Keep the test in the existing parser test file; no new test file and no production changes unless a reproducible defect appears.
- [x] Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet in hosted CI.
- [x] Record CI failure and correction; close after green CI on the final source revision.

## Constraints
- Work directly on `main`; no feature branches.
- Keep related tests grouped in `parser/parser_test.go`.
- Incrementally archive plan, status, and log.
- Do not claim local test execution; hosted CI is the validation source.
- CI failures do not block further work but must be diagnosed and corrected.

## Acceptance
- The embedded BOS real array and following ASCII integer appear as ordered siblings in the same nested array.
- BOS array end offset equals the following integer's start offset.
- The following integer has value 7 and occupies exactly one source byte.
- All four BOS token variants retain correct continuation behavior.
- All hosted CI gates pass on the final source commit.


- [x] Extended `TestParseSourceNestedBOSIEEE754RealsAcrossByteOrders` with an ASCII integer immediately following the embedded BOS payload.
- [x] Asserted the BOS array end offset, ordered following integer sibling, integer value 7, and exact one-byte source span for variants 128–131.
- Source test commit: `162d128602d4996951bf66423ce28a13f2dbb75c`; hosted CI validation pending.


## CI failure analysis and correction
- CI #3632 (run `50616896276`, source SHA `162d128602d4996951bf66423ce28a13f2dbb75c`) failed formatting and skipped the full test step. Inspection showed the source-edit replacement had matched an earlier unrelated nested cyclic-BOS test instead of the intended IEEE-754 test, leaving mis-indented lines there and an undefined `bosEnd` in the intended test.
- Restored the unrelated test and scoped the offset/sibling changes to `TestParseSourceNestedBOSIEEE754RealsAcrossByteOrders` in commit `501c73ecd9ee7c6290068b45b70b329941ce53e4`; replacement CI pending.


## Validation closure
- [x] CI #3633 (run `50617032921`, final source SHA `501c73ecd9ee7c6290068b45b70b329941ce53e4`) passed gofmt, `go test ./...`, Lexer and Parser 100.0% statement coverage and coverage gate, Race, all three configured Fuzz targets, and Vet.
- [x] Closed Increment 1441.
